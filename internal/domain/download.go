package domain

import "time"

type DownloadRequest struct {
	ID            string
	PackageID     string
	Actor         string
	Purpose       string
	MaskSensitive bool
	CreatedAt     time.Time
	ExpiresAt     time.Time
}
type DownloadGrant struct {
	Request DownloadRequest
	Allowed bool
	Reason  string
}

func (g DownloadGrant) Expired(now time.Time) bool { return now.After(g.Request.ExpiresAt) }
