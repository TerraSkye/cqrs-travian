package support

import "testing"

// Every layout's field types name that layout and no other, so a village's
// fields tell its layout (dorf1's "f<id>" background).
func TestResourceFieldLayoutIDRoundTrips(t *testing.T) {
	for id := range resourceFieldLayouts {
		if got := ResourceFieldLayoutID(ResourceFieldLayout(id)); got != id {
			t.Errorf("layout %d reads back as %d", id, got)
		}
	}
	if len(resourceFieldLayouts) != 12 {
		t.Errorf("%d layouts, want 12", len(resourceFieldLayouts))
	}
}
