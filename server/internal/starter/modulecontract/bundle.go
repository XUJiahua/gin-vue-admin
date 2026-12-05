package modulecontract

// Bundle is a transport receipt, never proof that a module satisfies its policy.
type Bundle struct {
	Format         string            `json:"format"`
	Generator      string            `json:"generator"`
	ManifestSHA256 string            `json:"manifestSha256"`
	Files          map[string]string `json:"files"`
}

type Seed struct {
	Contract  string `json:"contract"`
	Module    string `json:"module"`
	Policy    string `json:"policy"`
	Scope     string `json:"scope"`
	AutoGrant bool   `json:"autoGrant"`
}

func SeedFor(m Manifest) Seed {
	return Seed{Contract: Version, Module: m.Name, Policy: Policy, Scope: "all-starter-modules", AutoGrant: false}
}
