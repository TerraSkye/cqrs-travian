package ui

import (
	"bytes"
	"strings"
	"testing"
)

// With the gold, the clock posts the finish after asking; without it,
// nothing shows (Building.tpl: $session->gold >= 2).
func TestFinishNowClockOnlyWithGold(t *testing.T) {
	var out bytes.Buffer
	if err := FinishNow("/w", 2, "dorf2").Render(t.Context(), &out); err != nil {
		t.Fatal(err)
	}
	html := out.String()
	for _, want := range []string{`action="/w/plus/finish"`, `name="back" value="dorf2"`, `class="clock"`, `confirm(`} {
		if !strings.Contains(html, want) {
			t.Errorf("clock lacks %q: %s", want, html)
		}
	}

	out.Reset()
	if err := FinishNow("/w", 1, "").Render(t.Context(), &out); err != nil {
		t.Fatal(err)
	}
	if html := out.String(); strings.TrimSpace(html) != "" {
		t.Errorf("with 1 gold: %s", html)
	}
}
