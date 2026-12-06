package access

import (
	"encoding/json"
	"fmt"
)

type Space struct {
	ID           string `json:"id" gorm:"primaryKey"`
	Kind         string `json:"kind"`
	TenantID     string `json:"tenantId"`
	Bootstrapped bool   `json:"bootstrapped"`
	Version      int64  `json:"version"`
	Revision     int64  `json:"revision"`
}

func (Space) TableName() string { return "starter_access_namespaces" }

type Role struct {
	ID             string            `json:"id" gorm:"primaryKey"`
	Namespace      string            `json:"namespace"`
	Name           string            `json:"name"`
	CanonicalName  string            `json:"-"`
	Description    string            `json:"description"`
	Administrative bool              `json:"administrative"`
	Enabled        bool              `json:"enabled"`
	Deleted        bool              `json:"deleted"`
	Version        int64             `json:"version"`
	Permissions    map[string]string `json:"permissions" gorm:"-"`
	Profile        *Profile          `json:"profile,omitempty" gorm:"-"`
}

func (Role) TableName() string { return "starter_access_roles" }

type Grant struct {
	RoleID        string `gorm:"primaryKey"`
	PermissionKey string `gorm:"primaryKey"`
	DataRange     string
	Enabled       bool
}

func (Grant) TableName() string { return "starter_access_role_permissions" }

type Binding struct {
	ID                   string `json:"id" gorm:"primaryKey"`
	Namespace            string `json:"namespace"`
	Subject              string `json:"subject"`
	RoleID               string `json:"roleId"`
	Enabled              bool   `json:"enabled"`
	MembershipGeneration int64  `json:"membershipGeneration"`
	Version              int64  `json:"version"`
}

func (Binding) TableName() string { return "starter_access_bindings" }

type Profile struct {
	RoleID                  string            `json:"roleId" gorm:"primaryKey"`
	Namespace               string            `json:"namespace"`
	GrantsJSON              string            `json:"-"`
	AdministrativeRolesJSON string            `json:"-"`
	CanEditRoles            bool              `json:"canEditRoles"`
	CanBindRoles            bool              `json:"canBindRoles"`
	MembershipRead          string            `json:"membershipRead"`
	MembershipWrite         string            `json:"membershipWrite"`
	Version                 int64             `json:"version"`
	Grants                  map[string]string `json:"grants" gorm:"-"`
	AdministrativeRoles     []string          `json:"administrativeRoles" gorm:"-"`
}

func (Profile) TableName() string { return "starter_access_profiles" }
func (p *Profile) decode() error {
	if err := json.Unmarshal([]byte(p.GrantsJSON), &p.Grants); err != nil {
		return err
	}
	return json.Unmarshal([]byte(p.AdministrativeRolesJSON), &p.AdministrativeRoles)
}
func (p *Profile) encode() {
	p.GrantsJSON = stringJSON(p.Grants)
	p.AdministrativeRolesJSON = stringJSON(p.AdministrativeRoles)
}

type Membership struct {
	TenantID   string `json:"tenantId" gorm:"primaryKey"`
	Subject    string `json:"subject" gorm:"primaryKey"`
	ReadScope  string `json:"readScope"`
	WriteScope string `json:"writeScope"`
	Enabled    bool   `json:"enabled"`
	Generation int64  `json:"generation"`
	Version    int64  `json:"version"`
}

func (Membership) TableName() string { return "starter_memberships" }

type Detail struct {
	AuditEventID string `gorm:"primaryKey"`
	Namespace    string
	BeforeJSON   string
	AfterJSON    string
	ImpactHash   string
	CatalogHash  string
}

func (Detail) TableName() string { return "starter_access_change_details" }

type RoleInput struct {
	ID             string            `json:"id"`
	Name           string            `json:"name"`
	Description    string            `json:"description"`
	Enabled        bool              `json:"enabled"`
	Deleted        bool              `json:"deleted"`
	Version        int64             `json:"version"`
	Permissions    map[string]string `json:"permissions"`
	Administrative bool              `json:"administrative"`
}
type BindingItem struct {
	RoleID      string `json:"roleId"`
	Enabled     bool   `json:"enabled"`
	Reauthorize bool   `json:"reauthorize,omitempty"`
}
type BindingInput struct {
	Subject string        `json:"subject"`
	SetHash string        `json:"setHash"`
	Items   []BindingItem `json:"items"`
}
type MemberInput struct {
	Subject    string `json:"subject"`
	ReadScope  string `json:"readScope"`
	WriteScope string `json:"writeScope"`
	Enabled    bool   `json:"enabled"`
	Version    int64  `json:"version"`
}
type Mutation struct {
	Kind             string        `json:"kind"`
	ExpectedRevision int64         `json:"expectedRevision"`
	PreviewHash      string        `json:"previewHash"`
	Role             *RoleInput    `json:"role,omitempty"`
	Bindings         *BindingInput `json:"bindings,omitempty"`
	Member           *MemberInput  `json:"member,omitempty"`
}
type Report struct {
	Namespace   Space     `json:"namespace"`
	PreviewHash string    `json:"previewHash"`
	Before      any       `json:"before"`
	After       any       `json:"after"`
	Holders     []Binding `json:"holders"`
	SetHash     string    `json:"setHash,omitempty"`
}
type RoleList struct {
	Namespace   Space        `json:"namespace"`
	Roles       []Role       `json:"roles"`
	Permissions []Permission `json:"permissions"`
	CatalogHash string       `json:"catalogHash"`
}
type BindingList struct {
	Namespace  Space       `json:"namespace"`
	Subject    string      `json:"subject"`
	Bindings   []Binding   `json:"bindings"`
	SetHash    string      `json:"setHash"`
	Membership *Membership `json:"membership,omitempty"`
}

func stringJSON(v any) string { b, _ := json.Marshal(v); return string(b) }
func contains(values []string, k string) bool {
	for _, v := range values {
		if v == k {
			return true
		}
	}
	return false
}
func cloneError(err error, op string) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("%s: %w", op, err)
}
