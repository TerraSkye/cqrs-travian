package ui

import "testing"

func TestBBCode(t *testing.T) {
	for _, c := range []struct{ in, want string }{
		{"[b]bold[/b] [i]it[/i] [u]under[/u]", "<b>bold</b> <i>it</i> <u>under</u>"},
		{"[b][i]both[/i][/b]", "<b><i>both</i></b>"},
		{"[tid1] [hero]", `<img class="unit u1" src="/assets/img/x.gif" title="Legionnaire" alt="Legionnaire"> <img class="unit uhero" src="/assets/img/x.gif" title="Hero" alt="Hero">`},
		{"[tid51]", "[tid51]"},
		// A lone [i] is the toolbar's iron; [lumber] the legacy's long tag.
		{"100[i] 5[lumber]", `100<img src="/assets/img/x.gif" class="r3" title="Iron" alt="Iron"> 5<img src="/assets/img/x.gif" class="r1" title="Lumber" alt="Lumber">`},
		{"hi :)", `hi <img class="smiley happy" src="/assets/img/x.gif" alt=":)" title=":)">`},
		// What the player wrote is text: markup escaped, and an escape is
		// no smiley (&amp;) would read as ;) after escaping).
		{"<script>x</script> & ' )", "&lt;script&gt;x&lt;/script&gt; &amp; &#39; )"},
		{"&)", "&amp;)"},
		{"[b]<i>[/b]", "<b>&lt;i&gt;</b>"},
		{"a\nb", "a<br />\nb"},
		{"[player0]Bob[/player0] at [coor0]1|2[/coor0]", "Bob at 1|2"},
		{"[message]quoted[/message]", "quoted"},
		{"\x000\x00", "0"}, // a placeholder smuggled in is only text
	} {
		if got := BBCode(c.in); got != c.want {
			t.Errorf("BBCode(%q)\n got %q\nwant %q", c.in, got, c.want)
		}
	}
}
