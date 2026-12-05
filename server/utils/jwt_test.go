package utils

import (
	"github.com/flipped-aurora/gin-vue-admin/server/model/system/request"
	"testing"
)

// Distinct login sessions must remain independent when signed in the same second:
// logging out an old browser credential cannot revoke a newly-issued credential.
func TestNewLoginClaimsHaveDistinctSessionIDs(t *testing.T) {
	j := NewJWT()
	first := j.CreateClaims(request.BaseClaims{})
	second := j.CreateClaims(request.BaseClaims{})
	if first.RegisteredClaims.ID == "" || first.RegisteredClaims.ID == second.RegisteredClaims.ID {
		t.Fatal("login tokens share a session id")
	}
}
