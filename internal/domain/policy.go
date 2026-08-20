package domain

type RetentionPolicy struct {
	Days                  int
	AllowRollback         bool
	AllowDownload         bool
	RequireApproval       bool
	ProtectedEnvironments []string
}

func (p RetentionPolicy) Protects(env string) bool {
	for _, v := range p.ProtectedEnvironments {
		if v == env {
			return true
		}
	}
	return false
}
func (p RetentionPolicy) Valid() bool {
	return p.Days >= 0 && (!p.RequireApproval || p.AllowRollback || len(p.ProtectedEnvironments) > 0)
}
