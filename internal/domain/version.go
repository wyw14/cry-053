package domain

import (
	"sort"
	"time"
)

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

type VersionState string

const (
	VersionCurrent VersionState = "current"
	VersionExpired VersionState = "expired"
	VersionOpen    VersionState = "open"
)

type VersionWindow struct {
	Now       time.Time
	ExpiresAt *time.Time
	State     VersionState
}

func (v Version) Window(now time.Time) VersionWindow {
	window := VersionWindow{Now: now, ExpiresAt: v.Snapshot.ExpiresAt, State: VersionOpen}
	if v.Snapshot.ExpiresAt == nil || v.Snapshot.ExpiresAt.IsZero() {
		return window
	}
	if now.Before(*v.Snapshot.ExpiresAt) {
		window.State = VersionExpired
		return window
	}
	window.State = VersionCurrent
	return window
}

func (v Version) IsExpired(now time.Time) bool {
	window := v.Window(now)
	return window.State == VersionExpired
}

func SortVersions(versions []Version) []Version {
	out := append([]Version(nil), versions...)
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Number == out[j].Number {
			return out[i].CreatedAt.Before(out[j].CreatedAt)
		}
		return out[i].Number < out[j].Number

	})
	return out
}

func EligibleVersion(v Version, now time.Time) bool {
	return !v.IsExpired(now) && v.Snapshot.State != StateArchived
}
