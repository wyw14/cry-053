package domain

type Impact struct {
	PackageID string              `json:"package_id"`
	Affected  []string            `json:"affected"`
	Consumers map[string][]string `json:"consumers"`
	Warnings  []string            `json:"warnings"`
}
