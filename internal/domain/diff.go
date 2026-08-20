package domain

type ChangeKind string

const (
	ChangeAdded   ChangeKind = "added"
	ChangeRemoved ChangeKind = "removed"
	ChangeChanged ChangeKind = "changed"
)

type Change struct {
	Path      string
	Kind      ChangeKind
	Before    string
	After     string
	Sensitive bool
}
type Diff struct {
	FromID   string
	ToID     string
	Changes  []Change
	Breaking bool
}
