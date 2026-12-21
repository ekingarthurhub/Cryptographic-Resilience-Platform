package status

import "testing"

func TestModules(t *testing.T) {
	mods := Modules()
	if len(mods) != 4 {
		t.Fatalf("expected 4 modules, got %d", len(mods))
	}
	for i, m := range mods {
		if m.Number != i+1 {
			t.Errorf("module %q: expected number %d, got %d", m.Name, i+1, m.Number)
		}
		switch m.Status {
		case Planned, InProgress, Experimental, Stable:
		default:
			t.Errorf("module %q: unknown status %q", m.Name, m.Status)
		}
	}
}

// Nothing has shipped yet. Update this test when a module's first tested
// release ships, together with ROADMAP.md and README.md.
func TestNothingClaimedBeforeRelease(t *testing.T) {
	for _, m := range Modules() {
		if m.Status != Planned {
			t.Errorf("module %q is marked %q; no release has shipped yet", m.Name, m.Status)
		}
	}
}
