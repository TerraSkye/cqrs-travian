package ui

import (
	"bytes"
	"strings"
	"testing"
)

func TestFinishNowLinkAndTooLittleGold(t *testing.T) {
	var out bytes.Buffer
	if err := FinishNow("/w", 2, "dorf2").Render(t.Context(), &out); err != nil {
		t.Fatal(err)
	}
	html := out.String()
	for _, want := range []string{`action="/w/plus/finish"`, `name="back" value="dorf2"`, `class="build"`, `class="gold_g"`, `<b>2</b>`} {
		if !strings.Contains(html, want) {
			t.Errorf("link lacks %q", want)
		}
	}

	out.Reset()
	if err := FinishNow("/w", 1, "").Render(t.Context(), &out); err != nil {
		t.Fatal(err)
	}
	if html := out.String(); !strings.Contains(html, "too little gold") || strings.Contains(html, "<form") {
		t.Errorf("with 1 gold: %s", html)
	}
}
