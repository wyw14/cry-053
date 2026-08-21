package domain

import "time"

type ImportReport struct {
	ID                string
	PackageID         string
	Accepted          bool
	SourceCount       int
	ErrorCount        int
	WarningCount      int
	Issues            []ValidationIssue
	RepairSuggestions []string
	CreatedAt         time.Time
	DurationMillis    int64
}

func (r ImportReport) HasBlockingIssues() bool { return !r.Accepted || r.ErrorCount > 0 }

func (r ImportReport) RepairSummary() []string {
	return append([]string(nil), r.RepairSuggestions...)
}
