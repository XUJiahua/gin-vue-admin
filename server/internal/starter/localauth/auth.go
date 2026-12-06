// Package localauth validates local credentials without platform roles or globals.
package localauth

import (
	"context"
	"fmt"
	starteraudit "github.com/flipped-aurora/gin-vue-admin/server/internal/starter/audit"
	"time"

	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/identity"
	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// Claims retains the existing signed token wire format; AuthorityId grants nothing.
type Claims struct {
	UUID        uuid.UUID
	ID          uint
	Username    string
	NickName    string
	AuthorityId uint
	BufferTime  int64
	jwt.RegisteredClaims
}
type Service struct {
	ReadCookies bool
	db          *gorm.DB
	key         []byte
	issuer      string
}

func New(db *gorm.DB, key, issuer string) *Service {
	return &Service{db: db.Session(&gorm.Session{Logger: logger.Discard}), key: []byte(key), issuer: issuer}
}
func (s *Service) Issue(id uint, uid uuid.UUID, username, nickname string) (string, error) {
	return jwt.NewWithClaims(jwt.SigningMethodHS256, Claims{UUID: uid, ID: id, Username: username, NickName: nickname, RegisteredClaims: jwt.RegisteredClaims{ID: uuid.NewString(), Issuer: s.issuer, Audience: jwt.ClaimStrings{"GVA"}, NotBefore: jwt.NewNumericDate(time.Now().Add(-time.Second)), ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour))}}).SignedString(s.key)
}
func (s *Service) Parse(raw string) (*Claims, error) {
	token, err := jwt.ParseWithClaims(raw, &Claims{}, func(*jwt.Token) (any, error) { return s.key, nil }, jwt.WithValidMethods([]string{"HS256"}), jwt.WithIssuer(s.issuer), jwt.WithAudience("GVA"), jwt.WithExpirationRequired())
	if err != nil || token == nil || !token.Valid {
		return nil, identity.ErrUnauthenticated
	}
	c, ok := token.Claims.(*Claims)
	if !ok || c.UUID == uuid.Nil || c.ID == 0 {
		return nil, identity.ErrUnauthenticated
	}
	return c, nil
}
func (s *Service) Authenticate(ctx context.Context, raw string) (identity.Principal, error) {
	c, err := s.Parse(raw)
	if err != nil {
		return identity.Principal{}, err
	}
	var revoked int64
	if err = s.db.WithContext(ctx).Table("jwt_blacklists").Where("jwt = ?", raw).Count(&revoked).Error; err != nil {
		return identity.Principal{}, fmt.Errorf("session validation unavailable")
	}
	if revoked > 0 {
		return identity.Principal{}, identity.ErrUnauthenticated
	}
	var users []struct{ UUID string }
	err = s.db.WithContext(ctx).Table("sys_users").Select("uuid").Where("id = ? AND uuid = ? AND enable = 1 AND deleted_at IS NULL", c.ID, c.UUID.String()).Limit(2).Find(&users).Error
	if err != nil {
		return identity.Principal{}, fmt.Errorf("account validation unavailable")
	}
	if len(users) != 1 {
		return identity.Principal{}, identity.ErrUnauthenticated
	}
	return identity.GVA(users[0].UUID), nil
}
func (s *Service) Logout(c *gin.Context) error {
	raw := c.GetHeader("x-token")
	if raw == "" {
		return nil
	}
	claims, err := s.Parse(raw)
	if err != nil {
		return nil
	}
	err = s.db.WithContext(c.Request.Context()).Transaction(func(tx *gorm.DB) error {
		var count int64
		if err := tx.Table("jwt_blacklists").Where("jwt = ?", raw).Count(&count).Error; err != nil {
			return err
		}
		if count > 0 {
			return nil
		}
		if err := tx.Exec("INSERT INTO jwt_blacklists (jwt,created_at,updated_at) VALUES (?,?,?)", raw, time.Now().UTC(), time.Now().UTC()).Error; err != nil {
			return err
		}
		return tx.Create(&starteraudit.Event{ID: uuid.NewString(), Actor: "gva:" + claims.UUID.String(), Action: "session.logout", ResourceID: "local-session", CreatedAt: time.Now().UTC()}).Error
	})
	if err != nil {
		return fmt.Errorf("local session revocation unavailable")
	}
	return nil
}
