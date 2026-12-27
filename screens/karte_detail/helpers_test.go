package karte_detail

import (
	"testing"

	"cqrs-travian/engine/support"
)

func TestSimulatorLinkCarriesTheAnimals(t *testing.T) {
	if got := simulatorLink("/w", support.Troops{support.Rat: 3, support.Bear: 1}); got != "/w/warsim?target=4&u31=3&u37=1" {
		t.Errorf("link = %q", got)
	}
	if simulatorLink("/w", nil) != "" {
		t.Errorf("a link without animals")
	}
}
