package localauth

import (
	"context"
	"errors"
	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/identity"
	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/testutil"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"testing"
	"time"
)

func TestSignedCredentialAndLiveAccount(t *testing.T) {
	db := testutil.Open(t)
	ctx := context.Background()
	for _, q := range []string{"CREATE TABLE sys_users (id INTEGER PRIMARY KEY,uuid TEXT,enable INTEGER,deleted_at TIMESTAMP)", "CREATE TABLE jwt_blacklists (jwt TEXT)"} {
		if err := db.Exec(q).Error; err != nil {
			t.Fatal(err)
		}
	}
	uid := uuid.New()
	if err := db.Exec("INSERT INTO sys_users (id,uuid,enable) VALUES (1,?,1)", uid.String()).Error; err != nil {
		t.Fatal(err)
	}
	s := New(db, "a-fixture-secret-of-at-least-32-bytes", "fixture")
	token, err := s.Issue(1, uid, "alice", "")
	if err != nil {
		t.Fatal(err)
	}
	if p, err := s.Authenticate(ctx, token); err != nil || p.Subject != "gva:"+uid.String() {
		t.Fatal(p, err)
	}
	t.Run("disabled", func(t *testing.T) {
		db.Exec("UPDATE sys_users SET enable=2")
		defer db.Exec("UPDATE sys_users SET enable=1")
		if _, err := s.Authenticate(ctx, token); !errors.Is(err, identity.ErrUnauthenticated) {
			t.Fatal(err)
		}
	})
	t.Run("deleted", func(t *testing.T) {
		db.Exec("UPDATE sys_users SET deleted_at=?", time.Now())
		defer db.Exec("UPDATE sys_users SET deleted_at=NULL")
		if _, err := s.Authenticate(ctx, token); !errors.Is(err, identity.ErrUnauthenticated) {
			t.Fatal(err)
		}
	})
	t.Run("revoked", func(t *testing.T) {
		db.Exec("INSERT INTO jwt_blacklists (jwt) VALUES (?)", token)
		defer db.Exec("DELETE FROM jwt_blacklists")
		if _, err := s.Authenticate(ctx, token); !errors.Is(err, identity.ErrUnauthenticated) {
			t.Fatal(err)
		}
	})
	base := Claims{ID: 1, UUID: uid, RegisteredClaims: jwt.RegisteredClaims{Issuer: "fixture", Audience: jwt.ClaimStrings{"GVA"}, ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour))}}
	for _, name := range []string{"issuer", "audience", "expired", "no-expiry", "algorithm", "key", "zero-id", "zero-uuid"} {
		t.Run(name, func(t *testing.T) {
			c := base
			method := jwt.SigningMethodHS256
			key := s.key
			switch name {
			case "issuer":
				c.Issuer = "forged"
			case "audience":
				c.Audience = jwt.ClaimStrings{"other"}
			case "expired":
				c.ExpiresAt = jwt.NewNumericDate(time.Now().Add(-time.Hour))
			case "no-expiry":
				c.ExpiresAt = nil
			case "algorithm":
				method = jwt.SigningMethodHS384
			case "key":
				key = []byte("wrong")
			case "zero-id":
				c.ID = 0
			case "zero-uuid":
				c.UUID = uuid.Nil
			}
			raw, err := jwt.NewWithClaims(method, c).SignedString(key)
			if err != nil {
				t.Fatal(err)
			}
			if _, err = s.Authenticate(ctx, raw); !errors.Is(err, identity.ErrUnauthenticated) {
				t.Fatal(err)
			}
		})
	}
}
