// starterctl is an offline operator tool. It is never exposed by the application API.
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/accountprovision"
	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/attachmentimport"
	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/auditread"
	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/customerimport"
	"os"
	"regexp"
	"time"

	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/adminaccess"
	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/externalauth"
	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/legacyschema"
	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/legacyseed"
	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/members"
	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/migrate"
	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/projects"
	"github.com/glebarez/sqlite"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func run() error {
	if len(os.Args) < 2 {
		return fmt.Errorf("usage: starterctl audit-read|migrate|check|grant|seed|bind|unbind|admin-grant|admin-revoke|legacy-plugins|member-manager-grant|member-manager-revoke|attachment-import-check|attachment-import-apply|legacy-schema-check|legacy-schema-apply|legacy-schema-adopt|account-check|account-apply|customer-import-scan|customer-import-check|customer-import-apply -driver pgsql|sqlite (DSN from STARTER_DATABASE_DSN)")
	}
	flags := flag.NewFlagSet("starterctl", flag.ContinueOnError)
	globalAudit := flags.Bool("global-audit", false, "explicit operator selection of all tenant and global audit records")
	afterEvent := flags.String("after-event", "", "exclusive audit event cursor in selected scope")
	driver := flags.String("driver", "pgsql", "pgsql or sqlite")
	tenant := flags.String("tenant", "", "tenant slug for membership/manager commands")
	subject := flags.String("subject", "", "gva:<user UUID> for grant/bind commands")
	read := flags.String("read", "own", "none, own or tenant")
	write := flags.String("write", "none", "none, own or tenant")
	issuer := flags.String("issuer", "", "exact OIDC issuer (bind/unbind)")
	externalSubject := flags.String("external-subject", "", "OIDC sub, never email (bind/unbind)")
	plan := flags.String("plan", "", "reviewed JSON seed, attachment import or account provision plan")
	ack := flags.Bool("ack-shared-policy", false, "acknowledge membership affects all Starter modules")
	ackLegacy := flags.Bool("ack-legacy-metadata", false, "apply reviewed plugin metadata to an already initialized legacy schema, without role grants")
	sourceRoot := flags.String("source-root", "", "immutable local legacy snapshot root for attachment import")
	afterID := flags.Int64("after-id", 0, "exclusive legacy customer ID cursor for customer-import-scan")
	scanLimit := flags.Int("limit", 100, "customer-import-scan page size 1..100")
	passwordEnv := flags.String("password-env", "", "environment variable with a NEW local-password account credential (account-apply only)")
	snapshotSHA := flags.String("snapshot-sha256", "", "exact reviewed physical snapshot SHA for legacy-schema-adopt")
	planSHA := flags.String("plan-sha256", "", "exact reviewed raw plan SHA-256 for attachment-import-apply/account-apply")
	replace := flags.Bool("replace", false, "explicitly replace an existing binding with another local account")
	if err := flags.Parse(os.Args[2:]); err != nil {
		return err
	}
	command := os.Args[1]
	if command != "audit-read" && command != "migrate" && command != "check" && command != "grant" && command != "seed" && command != "bind" && command != "unbind" && command != "admin-grant" && command != "admin-revoke" && command != "legacy-plugins" && command != "member-manager-grant" && command != "member-manager-revoke" && command != "attachment-import-check" && command != "attachment-import-apply" && command != "legacy-schema-check" && command != "legacy-schema-apply" && command != "legacy-schema-adopt" && command != "account-check" && command != "account-apply" && command != "customer-import-scan" && command != "customer-import-check" && command != "customer-import-apply" {
		return fmt.Errorf("unknown command")
	}
	if flags.NArg() != 0 {
		return fmt.Errorf("unexpected arguments")
	}
	if command == "legacy-plugins" && !*ackLegacy {
		return fmt.Errorf("legacy-plugins requires -ack-legacy-metadata")
	}
	dsn := os.Getenv("STARTER_DATABASE_DSN")
	if dsn == "" {
		return fmt.Errorf("STARTER_DATABASE_DSN is required")
	}
	var dialect gorm.Dialector
	switch *driver {
	case "pgsql":
		dialect = postgres.Open(dsn)
	case "sqlite":
		dialect = sqlite.Open(dsn)
	default:
		return fmt.Errorf("unsupported driver")
	}
	// Do not log a connection string or credentials on connection failures.
	db, err := gorm.Open(dialect, &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	if err != nil {
		return fmt.Errorf("database connection failed (check driver and STARTER_DATABASE_DSN)")
	}
	sqlDB, err := db.DB()
	if err != nil {
		return err
	}
	defer sqlDB.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	switch command {
	case "audit-read":
		rows, err := auditread.Read(ctx, db, *tenant, *globalAudit, *afterEvent, *scanLimit)
		if err != nil {
			return err
		}
		return json.NewEncoder(os.Stdout).Encode(rows)
	case "customer-import-scan", "customer-import-check", "customer-import-apply":
		if err := migrate.Check(ctx, db); err != nil {
			return err
		}
		if command == "customer-import-scan" {
			report, err := customerimport.Scan(ctx, db, *afterID, *scanLimit)
			if err != nil {
				return err
			}
			return json.NewEncoder(os.Stdout).Encode(report)
		}
		report, err := customerimport.Run(ctx, db, *plan, *planSHA, command == "customer-import-apply")
		if err != nil {
			return err
		}
		return json.NewEncoder(os.Stdout).Encode(report)
	case "account-check", "account-apply":
		var secret []byte
		if command == "account-apply" && *passwordEnv != "" {
			if !regexp.MustCompile(`^[A-Z][A-Z0-9_]{2,99}$`).MatchString(*passwordEnv) {
				return fmt.Errorf("invalid password environment variable name")
			}
			value, ok := os.LookupEnv(*passwordEnv)
			if !ok {
				return fmt.Errorf("password environment variable is not set")
			}
			secret = []byte(value)
		}
		report, err := accountprovision.Run(ctx, db, *plan, *planSHA, secret, command == "account-apply")
		if err != nil {
			return err
		}
		return json.NewEncoder(os.Stdout).Encode(report)
	case "legacy-schema-check", "legacy-schema-apply", "legacy-schema-adopt":
		var report legacyschema.Report
		var err error
		switch command {
		case "legacy-schema-check":
			report, err = legacyschema.Inspect(ctx, db)
		case "legacy-schema-apply":
			report, err = legacyschema.Apply(ctx, db)
		case "legacy-schema-adopt":
			report, err = legacyschema.Adopt(ctx, db, *snapshotSHA)
		}
		if err != nil {
			return err
		}
		if err = json.NewEncoder(os.Stdout).Encode(report); err != nil {
			return err
		}
		if !report.Compatible {
			return fmt.Errorf("legacy schema is %s; review the JSON report", report.Status)
		}
		return nil
	case "migrate":
		return migrate.Apply(ctx, db)
	case "check":
		return migrate.Check(ctx, db)
	case "bind", "unbind":
		if err := migrate.Check(ctx, db); err != nil {
			return err
		}
		if command == "bind" {
			return externalauth.Bind(ctx, db, *issuer, *externalSubject, *subject, *replace)
		}
		return externalauth.Unbind(ctx, db, *issuer, *externalSubject)
	case "seed":
		if err := migrate.Check(ctx, db); err != nil {
			return err
		}
		return seed(ctx, db, *plan, *ack, projects.Membership{TenantID: *tenant, Subject: *subject, ReadScope: *read, WriteScope: *write})
	case "admin-grant", "admin-revoke", "legacy-plugins":
		if err := migrate.Check(ctx, db); err != nil {
			return err
		}
		if command == "legacy-plugins" {
			result, err := legacyseed.Apply(ctx, db)
			if err != nil {
				return err
			}
			fmt.Printf("plugin metadata: APIs=%d menus=%d already-applied=%t\n", result.APIs, result.Menus, result.AlreadyApplied)
			return nil
		}
		return adminaccess.Set(ctx, db, *subject, command == "admin-grant")
	case "member-manager-grant", "member-manager-revoke":
		if err := migrate.Check(ctx, db); err != nil {
			return err
		}
		return members.SetManager(ctx, db, *tenant, *subject, command == "member-manager-grant")
	case "attachment-import-check", "attachment-import-apply":
		if err := migrate.Check(ctx, db); err != nil {
			return err
		}
		report, err := attachmentimport.Run(ctx, db, *plan, *sourceRoot, *planSHA, command == "attachment-import-apply")
		if err != nil {
			return err
		}
		encoder := json.NewEncoder(os.Stdout)
		encoder.SetIndent("", "  ")
		return encoder.Encode(report)
	case "grant":
		if err := migrate.Check(ctx, db); err != nil {
			return err
		}
		return projects.Grant(ctx, db, projects.Membership{TenantID: *tenant, Subject: *subject, ReadScope: *read, WriteScope: *write})
	}
	return nil
}
func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if len(os.Args) > 1 && (os.Args[1] == "audit-read" || os.Args[1] == "attachment-import-check" || os.Args[1] == "attachment-import-apply" || os.Args[1] == "legacy-schema-check" || os.Args[1] == "legacy-schema-apply" || os.Args[1] == "legacy-schema-adopt" || os.Args[1] == "account-check" || os.Args[1] == "account-apply" || os.Args[1] == "customer-import-scan" || os.Args[1] == "customer-import-check" || os.Args[1] == "customer-import-apply") {
		return
	}
	fmt.Println("starter operation completed")
}
