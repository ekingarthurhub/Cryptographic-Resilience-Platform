// Package status records the development status of each module.
//
// The command-line tool reports these values, so they must match ROADMAP.md.
// A module moves from Planned only when a tested release ships.
package status

// Level is the development status of a module, as defined in ROADMAP.md.
type Level string

// Status levels, as defined in ROADMAP.md.
const (
	Planned      Level = "planned"
	InProgress   Level = "in progress"
	Experimental Level = "experimental"
	Stable       Level = "stable"
)

// Module describes one of the platform's four modules.
type Module struct {
	Number  int
	Name    string
	Summary string
	Status  Level
}

// Modules returns the four modules in roadmap order.
func Modules() []Module {
	return []Module{
		{1, "Discovery", "Scan cloud key management and HSMs; produce a CBOM", Planned},
		{2, "Reference architecture and templates", "HSM-anchored key hierarchy; AWS and Azure templates", Planned},
		{3, "Migration planner", "Compare the inventory with transition dates; order the work", Planned},
		{4, "Verification suite", "Check approved algorithms and HSM lineage", Planned},
	}
}
