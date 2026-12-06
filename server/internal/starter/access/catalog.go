// Package access owns application authorization. Identity, data bounds and delegation
// are checked independently; no role, login method or navigation entry is an admin bypass.
package access

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"sort"
	"strings"
)

var (
	ErrForbidden   = errors.New("permission denied")
	ErrUnavailable = errors.New("authorization storage unavailable")
	ErrInvalid     = errors.New("invalid authorization request")
	ErrNotFound    = errors.New("authorization resource not found")
	ErrConflict    = errors.New("authorization changed; refresh and retry")
	tenantPattern  = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9_-]{0,99}$`)
	modulePattern  = regexp.MustCompile(`^[a-z][a-z0-9]*$`)
)

type Permission struct {
	Key    string   `json:"key"`
	Mode   string   `json:"mode"`
	Ranges []string `json:"ranges"`
}
type Action struct {
	Name     string   `json:"name"`
	Required []string `json:"required"`
}
type ModuleSpec struct {
	ID          string       `json:"id"`
	Permissions []Permission `json:"permissions"`
	Actions     []Action     `json:"actions"`
}
type Catalog struct {
	Modules []ModuleSpec `json:"modules"`
}

func CRUDSpec(id string) ModuleSpec {
	s := ModuleSpec{ID: id}
	for _, a := range []string{"read", "create", "update", "delete"} {
		mode := "write"
		ranges := []string{"own", "tenant"}
		required := []string{id + "." + a}
		if a == "read" {
			mode = "read"
		}
		if a == "create" {
			ranges = []string{"own"}
		}
		if a == "update" || a == "delete" {
			required = []string{id + ".read", id + "." + a}
		}
		s.Permissions = append(s.Permissions, Permission{id + "." + a, mode, ranges})
		s.Actions = append(s.Actions, Action{a, required})
	}
	return s
}
func CoreCatalog() Catalog {
	c := Catalog{}
	for _, m := range []string{"projects", "customers", "attachments"} {
		c.Modules = append(c.Modules, CRUDSpec(m))
	}
	c.Modules = append(c.Modules, ModuleSpec{ID: "members", Permissions: []Permission{{"members.read", "manage", []string{"tenant"}}, {"members.manage", "manage", []string{"tenant"}}}, Actions: []Action{{"read", []string{"members.read"}}, {"manage", []string{"members.read", "members.manage"}}}})
	for _, scope := range []string{"platform", "tenant"} {
		m := ModuleSpec{ID: "access" + scope}
		for _, entity := range []string{"roles", "bindings"} {
			for _, verb := range []string{"read", "write"} {
				key := "access." + scope + "." + entity + "." + verb
				m.Permissions = append(m.Permissions, Permission{key, "manage", []string{scope}})
				keys := []string{key}
				if verb == "write" {
					keys = append(keys, "access."+scope+"."+entity+".read")
					if entity == "bindings" {
						keys = append(keys, "access."+scope+".roles.read")
					}
				}
				m.Actions = append(m.Actions, Action{entity + "." + verb, keys})
			}
		}
		c.Modules = append(c.Modules, m)
	}
	return c
}
func (c Catalog) Validate() error {
	seen := map[string]bool{}
	for _, m := range c.Modules {
		if !modulePattern.MatchString(m.ID) {
			return ErrInvalid
		}
		for _, p := range m.Permissions {
			if seen[p.Key] || !strings.HasPrefix(p.Key, strings.TrimPrefix(m.ID, "access")+".") && !strings.HasPrefix(p.Key, m.ID+".") && !strings.HasPrefix(p.Key, "access.") {
				return fmt.Errorf("invalid or duplicate permission: %s", p.Key)
			}
			seen[p.Key] = true
			if p.Mode != "read" && p.Mode != "write" && p.Mode != "manage" {
				return ErrInvalid
			}
			if len(p.Ranges) == 0 {
				return ErrInvalid
			}
			for _, r := range p.Ranges {
				if r != "own" && r != "tenant" && r != "platform" {
					return ErrInvalid
				}
			}
		}
		for _, a := range m.Actions {
			if len(a.Required) == 0 {
				return ErrInvalid
			}
			for _, k := range a.Required {
				if !seen[k] { // Check the entire module rather than declaration order.
					found := false
					for _, p := range m.Permissions {
						found = found || p.Key == k
					}
					if !found {
						return ErrInvalid
					}
				}
			}
		}
	}
	return nil
}
func (c Catalog) Permission(key string) (Permission, bool) {
	for _, m := range c.Modules {
		for _, p := range m.Permissions {
			if p.Key == key {
				return p, true
			}
		}
	}
	return Permission{}, false
}
func (c Catalog) Hash() string  { b, _ := json.Marshal(c); return fmt.Sprintf("%x", sha256.Sum256(b)) }
func ValidTenant(t string) bool { return tenantPattern.MatchString(t) }
func Namespace(tenant string) string {
	if tenant == "" {
		return "platform"
	}
	return "tenant:" + tenant
}
func Rank(s string) int {
	switch s {
	case "own":
		return 1
	case "tenant", "platform":
		return 2
	}
	return 0
}
func validScope(s string) bool { return s == "none" || s == "own" || s == "tenant" }
func sortedKeys(m map[string]string) []string {
	keys := []string{}
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}
