// Package accountprovision creates explicit, unprivileged business identities
// offline. It never grants roles, tenant access, managers or platform access.
package accountprovision

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	starteraudit "github.com/flipped-aurora/gin-vue-admin/server/internal/starter/audit"
	"io"
	"os"
	"regexp"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/httpinput"
	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/legacyschema"
	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/migrate"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

const Format = "starter-account-provision/v1"
const LocalPassword = "local-password"
const ExternalOnly = "external-only"
const maxPlanBytes = 16 * 1024

type Plan struct {
	Format   string `json:"format"`
	UUID     string `json:"uuid"`
	Username string `json:"username"`
	Nickname string `json:"nickname"`
	Mode     string `json:"mode"`
}
type Report struct {
	Format     string `json:"format"`
	PlanSHA256 string `json:"planSha256"`
	Subject    string `json:"subject"`
	Username   string `json:"username"`
	Mode       string `json:"mode"`
	Status     string `json:"status"`
	UserID     uint64 `json:"userId,omitempty"`
}
type proof struct {
	UserUUID    string `gorm:"primaryKey"`
	Username    string
	UserID      uint64
	EntrySHA256 string
	PlanSHA256  string
	Mode        string
	CreatedAt   time.Time
}

func (proof) TableName() string { return "starter_account_provisions" }

// Explicit fields avoid SysUser's legacy role/default-avatar defaults and hooks.
type account struct {
	ID          uint64 `gorm:"primaryKey"`
	UUID        string
	Username    string
	Password    string
	NickName    string
	AuthorityID uint64
	Enable      int
	HeaderImg   string
	CreatedAt   time.Time
	UpdatedAt   time.Time
	DeletedAt   *time.Time
}

func (account) TableName() string { return "sys_users" }
func digest(raw []byte) string    { sum := sha256.Sum256(raw); return hex.EncodeToString(sum[:]) }
func validText(s string, max int) bool {
	if !utf8.ValidString(s) || s != strings.TrimSpace(s) || utf8.RuneCountInString(s) < 1 || utf8.RuneCountInString(s) > max {
		return false
	}
	for _, r := range s {
		if unicode.IsControl(r) {
			return false
		}
	}
	return true
}
func parse(raw []byte) (Plan, error) {
	var p Plan
	if len(raw) > maxPlanBytes || httpinput.Decode(raw, &p) != nil {
		return p, fmt.Errorf("invalid account plan")
	}
	// Go's struct decoder accepts case aliases; a reviewed plan accepts exact keys.
	var fields map[string]json.RawMessage
	if json.Unmarshal(raw, &fields) != nil {
		return p, fmt.Errorf("invalid account plan")
	}
	for key := range fields {
		if key != "format" && key != "uuid" && key != "username" && key != "nickname" && key != "mode" {
			return p, fmt.Errorf("invalid account plan field")
		}
	}
	id, err := uuid.Parse(p.UUID)
	if err != nil || id == uuid.Nil || p.UUID != id.String() || p.Format != Format || !regexp.MustCompile(`^[a-z][a-z0-9._-]{2,63}$`).MatchString(p.Username) || !validText(p.Nickname, 100) || (p.Mode != LocalPassword && p.Mode != ExternalOnly) {
		return p, fmt.Errorf("invalid account plan")
	}
	return p, nil
}
func readPlan(path string) (Plan, string, error) {
	var empty Plan
	info, err := os.Lstat(path)
	if err != nil || !info.Mode().IsRegular() || info.Size() > maxPlanBytes {
		return empty, "", fmt.Errorf("account plan must be a regular file of at most 16 KiB")
	}
	file, err := os.Open(path)
	if err != nil {
		return empty, "", fmt.Errorf("account plan unavailable")
	}
	defer file.Close()
	raw, err := io.ReadAll(io.LimitReader(file, maxPlanBytes+1))
	if err != nil {
		return empty, "", fmt.Errorf("account plan unavailable")
	}
	p, err := parse(raw)
	if err != nil {
		return empty, "", err
	}
	return p, digest(raw), nil
}
func entrySHA(p Plan) string { raw, _ := json.Marshal(p); return digest(raw) }
func validatePassword(secret []byte) error {
	if len(secret) < 12 || len(secret) > 72 || !utf8.Valid(secret) {
		return fmt.Errorf("password must be 12..72 valid UTF-8 bytes")
	}
	for _, r := range string(secret) {
		if unicode.IsControl(r) {
			return fmt.Errorf("password must not contain control characters")
		}
	}
	return nil
}
func unusedIdentity(ctx context.Context, db *gorm.DB, p Plan) error {
	var count int64
	for _, q := range []struct {
		table, where string
		value        any
	}{
		{"sys_authorities", "authority_id = ?", 0},
		{"casbin_rule", "v0 = ?", "0"},
		{"starter_memberships", "subject = ?", "gva:" + p.UUID},
		{"starter_membership_managers", "subject = ?", "gva:" + p.UUID},
		{"starter_platform_admins", "subject = ?", "gva:" + p.UUID},
		{"starter_identity_bindings", "LOWER(user_uuid) = ?", p.UUID},
	} {
		if migrate.IsV2(db) && (q.table == "sys_authorities" || q.table == "casbin_rule" || q.table == "starter_platform_admins") {
			continue
		}
		if err := db.WithContext(ctx).Table(q.table).Where(q.where, q.value).Count(&count).Error; err != nil {
			return fmt.Errorf("account eligibility unavailable")
		}
		if count != 0 {
			return fmt.Errorf("account identity or neutral role has existing grants; review explicitly")
		}
	}
	return nil
}

// Match legal UUID text aliases in old data without rewriting/adopting them.
func uuidExpression(column string) string {
	return "REPLACE(REPLACE(REPLACE(REPLACE(LOWER(" + column + "), 'urn:uuid:', ''), '-', ''), '{', ''), '}', '')"
}
func state(ctx context.Context, db *gorm.DB, p Plan) (string, account, error) {
	var proofs []proof
	if err := db.WithContext(ctx).Where(uuidExpression("user_uuid")+" = ? OR LOWER(username) = ?", strings.ReplaceAll(p.UUID, "-", ""), p.Username).Limit(3).Find(&proofs).Error; err != nil {
		return "", account{}, fmt.Errorf("account provision ledger unavailable")
	}
	var users []account
	if err := db.WithContext(ctx).Where(uuidExpression("uuid")+" = ? OR LOWER(username) = ?", strings.ReplaceAll(p.UUID, "-", ""), p.Username).Limit(3).Find(&users).Error; err != nil {
		return "", account{}, fmt.Errorf("account identities unavailable")
	}
	if len(proofs) == 0 {
		if len(users) != 0 {
			return "", account{}, fmt.Errorf("account identity already exists; automatic adoption is forbidden")
		}
		if err := unusedIdentity(ctx, db, p); err != nil {
			return "", account{}, err
		}
		return "ready", account{}, nil
	}
	if len(proofs) != 1 || len(users) != 1 {
		return "", account{}, fmt.Errorf("provisioned account missing or ambiguous")
	}
	row, user := proofs[0], users[0]
	if row.UserUUID != p.UUID || row.Username != p.Username || row.EntrySHA256 != entrySHA(p) || row.Mode != p.Mode || row.UserID != user.ID || row.CreatedAt.IsZero() || !regexp.MustCompile(`^[a-f0-9]{64}$`).MatchString(row.PlanSHA256) || user.ID == 0 || user.UUID != p.UUID || user.Username != p.Username {
		return "", account{}, fmt.Errorf("provisioned account mapping changed; automatic reassignment is forbidden")
	}
	if p.Mode == ExternalOnly && user.Password != "" {
		return "", account{}, fmt.Errorf("external-only credential mode changed; review explicitly")
	}
	switch {
	case user.DeletedAt != nil:
		return "already_deleted", user, nil
	case user.Enable != 1:
		return "already_disabled", user, nil
	default:
		return "already_provisioned", user, nil
	}
}
func lock(tx *gorm.DB) error {
	if tx.Dialector.Name() != "postgres" {
		return nil
	}
	if err := tx.Exec("SELECT pg_advisory_xact_lock(71463022007)").Error; err != nil {
		return err
	}
	// Stop legacy account/role writers during the final identity check and insert.
	for _, statement := range []string{"LOCK TABLE sys_users IN SHARE ROW EXCLUSIVE MODE", "LOCK TABLE sys_authorities IN SHARE MODE", "LOCK TABLE casbin_rule IN SHARE MODE"} {
		if migrate.IsV2(tx) && statement != "LOCK TABLE sys_users IN SHARE ROW EXCLUSIVE MODE" {
			continue
		}
		if err := tx.Exec(statement).Error; err != nil {
			return err
		}
	}
	return nil
}

// Run checks without writes or secrets when apply=false. New local credentials
// are supplied separately from the reviewed plan; replay never resets them.
func Run(ctx context.Context, db *gorm.DB, planPath, expectedSHA string, secret []byte, apply bool) (Report, error) {
	if db == nil {
		return Report{}, fmt.Errorf("account database is not configured")
	}
	p, planSHA, err := readPlan(planPath)
	if err != nil {
		return Report{}, err
	}
	if apply && expectedSHA != planSHA {
		return Report{}, fmt.Errorf("account apply requires the exact reviewed plan SHA-256")
	}
	// Disable all SQL parameter logging for this credential-bearing operator path.
	db = db.Session(&gorm.Session{Logger: logger.Discard}).WithContext(ctx)
	if err = migrate.Check(ctx, db); err != nil {
		return Report{}, fmt.Errorf("account provisioning requires offline Starter migration")
	}
	if !migrate.IsV2(db) {
		if err = legacyschema.Check(ctx, db); err != nil {
			return Report{}, fmt.Errorf("account provisioning requires a ready legacy schema")
		}
	}
	report := Report{Format: "starter-account-provision-report/v1", PlanSHA256: planSHA, Subject: "gva:" + p.UUID, Username: p.Username, Mode: p.Mode}
	if !apply {
		var user account
		report.Status, user, err = state(ctx, db, p)
		report.UserID = user.ID
		if err != nil {
			return Report{}, err
		}
		return report, nil
	}
	if p.Mode == ExternalOnly && len(secret) != 0 {
		return Report{}, fmt.Errorf("external-only provisioning does not accept a password")
	}
	// Hash outside the transaction; retries may find an already provisioned row.
	status, _, err := state(ctx, db, p)
	if err != nil {
		return Report{}, err
	}
	passwordHash := ""
	if status == "ready" && p.Mode == LocalPassword {
		if err = validatePassword(secret); err != nil {
			return Report{}, err
		}
		hash, hashErr := bcrypt.GenerateFromPassword(secret, bcrypt.DefaultCost)
		if hashErr != nil {
			return Report{}, fmt.Errorf("credential hashing failed")
		}
		passwordHash = string(hash)
	}
	err = db.Transaction(func(tx *gorm.DB) error {
		if err := lock(tx); err != nil {
			return fmt.Errorf("account provision lock unavailable")
		}
		status, user, err := state(ctx, tx, p)
		if err != nil {
			return err
		}
		if status != "ready" {
			report.Status = status
			report.UserID = user.ID
			return nil
		}
		if p.Mode == LocalPassword && passwordHash == "" {
			return fmt.Errorf("local credential unavailable; check and retry")
		}
		now := time.Now().UTC()
		user = account{UUID: p.UUID, Username: p.Username, Password: passwordHash, NickName: p.Nickname, AuthorityID: 0, Enable: 1, HeaderImg: "", CreatedAt: now, UpdatedAt: now}
		if err = tx.Create(&user).Error; err != nil {
			return fmt.Errorf("account insert failed")
		}
		var count int64
		if !migrate.IsV2(tx) {
			if err = tx.Table("sys_user_authority").Where("sys_user_id = ?", user.ID).Count(&count).Error; err != nil || count != 0 {
				return fmt.Errorf("new local account ID has legacy role bindings; review explicitly")
			}
		}
		if err = tx.Create(&proof{UserUUID: p.UUID, Username: p.Username, UserID: user.ID, EntrySHA256: entrySHA(p), PlanSHA256: planSHA, Mode: p.Mode, CreatedAt: now}).Error; err != nil {
			return fmt.Errorf("account provision ledger write failed")
		}
		if err = tx.Create(&starteraudit.Event{ID: uuid.NewString(), TenantID: "", Actor: "operator:starterctl", Action: "account.provision", ResourceID: "gva:" + p.UUID, CreatedAt: now}).Error; err != nil {
			return fmt.Errorf("account provision audit unavailable")
		}
		report.Status = "provisioned"
		report.UserID = user.ID
		return nil
	})
	if err != nil {
		return Report{}, err
	}
	return report, nil
}
