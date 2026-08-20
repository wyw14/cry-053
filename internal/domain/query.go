package domain

type PackageQuery struct {
	Text        string
	State       PackageState
	Environment string
	Label       string
	Limit       int
	Offset      int
}
type QueryPage struct {
	Items  []ConfigPackage
	Total  int
	Offset int
	Limit  int
}
