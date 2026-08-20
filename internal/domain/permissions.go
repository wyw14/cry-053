package domain

type Permission string

const (
	PermissionRead     Permission = "config:read"
	PermissionImport   Permission = "config:import"
	PermissionApprove  Permission = "config:approve"
	PermissionDownload Permission = "config:download"
	PermissionAudit    Permission = "config:audit"
)

type Principal struct {
	ID          string
	Roles       []string
	Permissions []Permission
}

func (p Principal) Can(required Permission) bool {
	for _, v := range p.Permissions {
		if v == required {
			return true
		}
	}
	return false
}
