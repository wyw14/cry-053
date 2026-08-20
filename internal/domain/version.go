package domain

import "time"

type Version struct {
	PackageID  string
	Number     int
	Label      string
	State      PackageState
	Snapshot   ConfigPackage
	CreatedAt  time.Time
	CreatedBy  string
	ReplacedBy int
}

func (v Version) IsExpired(now time.Time) bool {
	return v.Snapshot.ExpiresAt != nil && now.After(*v.Snapshot.ExpiresAt)
}
