package htmltest

import (
	"errors"
	"io/fs"
	"net/url"
	"os"
	"path"
	"regexp"
	"slices"
	"strings"
	"testing"

	"golang.org/x/net/html"
)

// CompareGolden compares page, as the Go port renders it, with a page the
// legacy PHP game served (phpPath, fetched by tools/php-reference). It
// compares their skeletons (see Skeleton) rather than the HTML, since the
// two worlds differ in names, numbers and URLs.
//
// The differences that remain are accepted in phpPath + ".diff", a diff of
// the PHP skeleton against ours: the test fails when they change, so a
// screen can't drift from the original unnoticed, and the file lists what is
// still to port. After a deliberate change, rewrite it with
//
//	GOLDEN_UPDATE=1 go test ./screens/...
//
// and review the .diff in the commit like any other change.
func CompareGolden(t *testing.T, phpPath, page string) {
	t.Helper()
	php, err := os.ReadFile(phpPath)
	if err != nil {
		t.Fatalf("read the PHP golden: %v (fetch it with go run ./tools/php-reference)", err)
	}
	got := Diff(Skeleton(t, string(php)), Skeleton(t, page), "php", "go")

	diffPath := phpPath + ".diff"
	if os.Getenv("GOLDEN_UPDATE") != "" {
		if err := os.WriteFile(diffPath, []byte(got), 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	want, err := os.ReadFile(diffPath)
	if errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("no accepted differences in %s yet; create it with GOLDEN_UPDATE=1. The differences:\n%s", diffPath, got)
	}
	if err != nil {
		t.Fatal(err)
	}
	if got != string(want) {
		t.Errorf("the page's differences from the PHP original changed.\nDiff of the accepted differences (%s) against now:\n%s\nIf the change is intended, rerun with GOLDEN_UPDATE=1.",
			diffPath, Diff(string(want), got, "accepted", "now"))
	}
}

// skipped elements carry no structure worth comparing: behaviour, styling
// and line breaks.
var skipped = map[string]bool{"script": true, "style": true, "noscript": true, "br": true}

var digits = regexp.MustCompile(`[0-9]+`)

// Skeleton reduces a page's body to an outline, one element per line,
// indented by depth: the tag with its id and sorted classes, the link target
// (see linkTarget), alt and title, and the text, with every number masked as
// "#". It keeps what makes two pages look and read alike and drops what
// differs between any two worlds: values, names in URLs, whitespace,
// scripts and styles.
func Skeleton(t *testing.T, page string) string {
	t.Helper()
	doc := Parse(t, page)
	body := doc.All("body", "")
	if len(body) == 0 {
		t.Fatal("skeleton: no body")
	}
	var b strings.Builder
	var walk func(n *html.Node, depth int)
	walk = func(n *html.Node, depth int) {
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			switch c.Type {
			case html.TextNode:
				if s := normText(c.Data); s != "" {
					writeLine(&b, depth, `"`+s+`"`)
				}
			case html.ElementNode:
				if skipped[c.Data] {
					continue
				}
				writeLine(&b, depth, describe(Node{c}))
				walk(c, depth+1)
			}
		}
	}
	walk(body[0].Node, 0)
	return b.String()
}

func writeLine(b *strings.Builder, depth int, s string) {
	b.WriteString(strings.Repeat("  ", depth))
	b.WriteString(s)
	b.WriteByte('\n')
}

func describe(n Node) string {
	var b strings.Builder
	b.WriteString(n.Data)
	if id, ok := n.Attr("id"); ok && id != "" {
		b.WriteString("#" + id)
	}
	if class, ok := n.Attr("class"); ok {
		classes := strings.Fields(class)
		slices.Sort(classes)
		for _, c := range classes {
			b.WriteString("." + c)
		}
	}
	if href, ok := n.Attr("href"); ok {
		b.WriteString(" → " + linkTarget(href))
	}
	for _, key := range []string{"alt", "title"} {
		if v, ok := n.Attr(key); ok {
			if v = normText(v); v != "" {
				b.WriteString(" " + key + `="` + v + `"`)
			}
		}
	}
	return b.String()
}

// linkTarget reduces a link to the page it opens and the parameters it
// passes: "build.php?id=3" (PHP) and "/<world>/build?id=3" (Go) both
// become "build?id", an absolute link to the homepage "/".
func linkTarget(href string) string {
	if href == "#" || strings.HasPrefix(href, "javascript:") {
		return "#"
	}
	u, err := url.Parse(href)
	if err != nil {
		return href
	}
	page := strings.TrimSuffix(path.Base(u.Path), ".php")
	if page == "." || page == "/" {
		page = "/"
	}
	keys := make([]string, 0, len(u.Query()))
	for k := range u.Query() {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	if len(keys) > 0 {
		page += "?" + strings.Join(keys, "&")
	}
	if u.Fragment != "" {
		page += "#"
	}
	return page
}

func normText(s string) string {
	s = strings.Join(strings.Fields(strings.ReplaceAll(s, "\u00a0", " ")), " ")
	return digits.ReplaceAllString(s, "#")
}

// Diff is a unified-style line diff of a against b ("" when equal), the
// lines prefixed with " ", "-" (only in a) or "+" (only in b), unchanged
// runs longer than six lines shortened to their first and last three.
func Diff(a, b, nameA, nameB string) string {
	if a == b {
		return ""
	}
	x := strings.Split(strings.TrimSuffix(a, "\n"), "\n")
	y := strings.Split(strings.TrimSuffix(b, "\n"), "\n")
	// lcs[i][j] is the length of the longest common subsequence of x[i:]
	// and y[j:].
	lcs := make([][]int, len(x)+1)
	for i := range lcs {
		lcs[i] = make([]int, len(y)+1)
	}
	for i := len(x) - 1; i >= 0; i-- {
		for j := len(y) - 1; j >= 0; j-- {
			if x[i] == y[j] {
				lcs[i][j] = lcs[i+1][j+1] + 1
			} else {
				lcs[i][j] = max(lcs[i+1][j], lcs[i][j+1])
			}
		}
	}

	var out strings.Builder
	out.WriteString("--- " + nameA + "\n+++ " + nameB + "\n")
	var same []string
	flush := func() {
		if len(same) > 6 {
			same = append(append(same[:3:3], "  …"), same[len(same)-3:]...)
		}
		for _, s := range same {
			out.WriteString(s + "\n")
		}
		same = same[:0]
	}
	i, j := 0, 0
	for i < len(x) || j < len(y) {
		switch {
		case i < len(x) && j < len(y) && x[i] == y[j]:
			same = append(same, " "+x[i])
			i++
			j++
		case j < len(y) && (i == len(x) || lcs[i][j+1] >= lcs[i+1][j]):
			flush()
			out.WriteString("+" + y[j] + "\n")
			j++
		default:
			flush()
			out.WriteString("-" + x[i] + "\n")
			i++
		}
	}
	flush()
	return out.String()
}
