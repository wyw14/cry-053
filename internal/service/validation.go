package service

import (
	"bytes"
	"context"
	"cry-053/internal/domain"
	"cry-053/internal/parser"
	"cry-053/internal/validator"
	"time"
)

func (s *Application) ValidateDetailed(ctx context.Context, body []byte) (domain.ConfigPackage, domain.ValidationReport, domain.ImportReport, error) {
	start := time.Now()
	parsed, err := parser.Parse(bytes.NewReader(body))
	if err != nil {
		return domain.ConfigPackage{}, domain.ValidationReport{}, domain.ImportReport{}, err
	}
	p := parser.Normalize(parsed.Package)
	report := s.engine.Validate(p, parsed.Digest)
	report.Issues = append(report.Issues, validator.Semantic(p)...)
	report.Issues = append(report.Issues, validator.Warnings(p)...)
	errorsCount, warnings := 0, 0
	for _, i := range report.Issues {
		if i.Severity == "warning" {
			warnings++
		} else {
			errorsCount++
		}
	}
	result := domain.ImportReport{
		ID: parsed.Digest, PackageID: p.ID, Accepted: errorsCount == 0,
		SourceCount: len(p.Sources), ErrorCount: errorsCount, WarningCount: warnings,
		Issues: report.Issues, CreatedAt: time.Now().UTC(), DurationMillis: time.Since(start).Milliseconds(),
	}
	return p, report, result, nil
}
