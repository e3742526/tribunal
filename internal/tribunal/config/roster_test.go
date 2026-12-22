package config

import (
	"slices"
	"strings"
	"testing"

	"github.com/e3742526/tribunal/internal/sharedcatalog"
	"github.com/e3742526/tribunal/internal/tribunal/domain"
)

// Check each shipped pair while keeping user-provided panel IDs open-ended.
func TestDefaultPanelIsRosterBacked(t *testing.T) {
	panel, err := domain.ParsePanel(DefaultPanel)
	if err != nil {
		t.Fatalf("default panel does not parse: %v", err)
	}
	if len(panel.Reviewers) < 3 {
		t.Fatalf("default panel has %d reviewers, want at least 3 for cross-family diversity", len(panel.Reviewers))
	}
	families := map[string]bool{}
	for _, reviewer := range panel.Reviewers {
		if _, ok := sharedcatalog.LookupAdapter(reviewer.Adapter); !ok {
			t.Errorf("default panel names adapter %q, which the shared roster does not carry", reviewer.Adapter)
		}
		if !slices.Contains(sharedcatalog.MaintainedModelsFor(reviewer.Adapter), reviewer.Model) {
			t.Errorf("default panel names unmaintained pair %s/%s", reviewer.Adapter, reviewer.Model)
		}
		families[reviewer.Family] = true
	}
	if len(families) < 3 {
		t.Errorf("default panel spans %d adapter families, want 3", len(families))
	}
	if strings.Contains(DefaultPanel, "(") {
		t.Error("default panel must name provider model IDs, not display names")
	}
}
