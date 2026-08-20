package repository

import (
	"cry-053/internal/domain"
	"errors"
)

var ErrNotFound = errors.New("not found")
var ErrConflict = errors.New("conflict")

type Store interface {
	Begin() Transaction
	GetPackage(id string) (domain.ConfigPackage, error)
	ListPackages() []domain.ConfigPackage
	GetReport(id string) (domain.ValidationReport, error)
	SaveReport(domain.ValidationReport)
	AppendAudit(domain.AuditEvent)
	Audits(id string) []domain.AuditEvent
	Versions(id string) []domain.Version
}

type Transaction interface {
	PutPackage(domain.ConfigPackage) error
	DeletePackage(id string) error
	Commit() error
	Rollback()
}
