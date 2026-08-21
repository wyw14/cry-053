package domain

import "time"

type PackageState string

const (
	StateDraft     PackageState = "draft"
	StatePending   PackageState = "pending_approval"
	StatePublished PackageState = "published"
	StateWithdrawn PackageState = "withdrawn"
	StateArchived  PackageState = "archived"
)

type ConfigType struct {
	Name      string
	Required  []string
	Sensitive []string
	Rules     []FieldRule
}

// FieldRule describes the user-visible contract for one configuration value.
type FieldRule struct {
	Name      string
	Aliases   []string
	Required  bool
	Sensitive bool
	TrimSpace bool
	MinLength int
}

type DataSource struct {
	Name        string            `json:"name"`
	Type        string            `json:"type"`
	Environment string            `json:"environment"`
	Endpoint    string            `json:"endpoint"`
	References  []string          `json:"references"`
	Values      map[string]string `json:"values"`
}

type ConfigPackage struct {
	ID        string       `json:"id"`
	Label     string       `json:"label"`
	State     PackageState `json:"state"`
	Version   int          `json:"version"`
	Sources   []DataSource `json:"sources"`
	CreatedAt time.Time    `json:"created_at"`
	UpdatedAt time.Time    `json:"updated_at"`
	CreatedBy string       `json:"created_by"`
	ExpiresAt *time.Time   `json:"expires_at,omitempty"`
}

type ValidationIssue struct {
	Code     string `json:"code"`
	Path     string `json:"path"`
	Line     int    `json:"line"`
	Message  string `json:"message"`
	Severity string `json:"severity"`
}

type ValidationReport struct {
	PackageID string            `json:"package_id"`
	Valid     bool              `json:"valid"`
	Issues    []ValidationIssue `json:"issues"`
	CheckedAt time.Time         `json:"checked_at"`
	Digest    string            `json:"digest"`
}

type AuditEvent struct {
	ID        string
	PackageID string
	Action    string
	Actor     string
	Details   string
	At        time.Time
}

type HealthResult struct {
	Source    string    `json:"source"`
	Healthy   bool      `json:"healthy"`
	Detail    string    `json:"detail"`
	CheckedAt time.Time `json:"checked_at"`
}
