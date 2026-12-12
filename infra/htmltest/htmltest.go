// Package htmltest parses a rendered page for tests that assert its
// structure (ids, classes, nesting, attributes) rather than substrings.
package htmltest

import (
	"regexp"
	"strconv"
	"strings"
	"testing"

	"golang.org/x/net/html"
)

// Node wraps a parsed element.
type Node struct{ *html.Node }

// Parse parses page; the test fails when it cannot be parsed.
func Parse(t *testing.T, page string) Node {
	t.Helper()
	doc, err := html.Parse(strings.NewReader(page))
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	return Node{doc}
}

// Attr is the value of an attribute, "" and false without it.
func (n Node) Attr(name string) (string, bool) {
	for _, a := range n.Node.Attr {
		if a.Key == name {
			return a.Val, true
		}
	}
	return "", false
}

// HasClass reports whether the element carries class.
func (n Node) HasClass(class string) bool {
	v, _ := n.Attr("class")
	for _, c := range strings.Fields(v) {
		if c == class {
			return true
		}
	}
	return false
}

// Is reports whether the element is tag (any with "") with class (any
// with "").
func (n Node) Is(tag, class string) bool {
	return n.Type == html.ElementNode && (tag == "" || n.Data == tag) && (class == "" || n.HasClass(class))
}

// Find lists the descendants (not n itself) for which match reports
// true, in document order.
func (n Node) Find(match func(Node) bool) []Node {
	var out []Node
	var walk func(*html.Node)
	walk = func(c *html.Node) {
		for ; c != nil; c = c.NextSibling {
			if c.Type == html.ElementNode && match(Node{c}) {
				out = append(out, Node{c})
			}
			walk(c.FirstChild)
		}
	}
	walk(n.FirstChild)
	return out
}

// All lists the descendants that are tag with class ("" for any).
func (n Node) All(tag, class string) []Node {
	return n.Find(func(c Node) bool { return c.Is(tag, class) })
}

// ByID is the descendant with the id, or nil.
func (n Node) ByID(id string) *Node {
	found := n.Find(func(c Node) bool { v, _ := c.Attr("id"); return v == id })
	if len(found) == 0 {
		return nil
	}
	return &found[0]
}

// Children lists the direct child elements that are tag ("" for any).
func (n Node) Children(tag string) []Node {
	var out []Node
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		if c.Type == html.ElementNode && (tag == "" || c.Data == tag) {
			out = append(out, Node{c})
		}
	}
	return out
}

// Text is the element's text content, whitespace collapsed.
func (n Node) Text() string {
	var b strings.Builder
	var walk func(*html.Node)
	walk = func(c *html.Node) {
		for ; c != nil; c = c.NextSibling {
			if c.Type == html.TextNode {
				b.WriteString(c.Data)
			}
			walk(c.FirstChild)
		}
	}
	walk(n.FirstChild)
	return strings.Join(strings.Fields(b.String()), " ")
}

// Inputs maps the names of the input elements under n to the nodes.
func (n Node) Inputs() map[string]Node {
	out := make(map[string]Node)
	for _, in := range n.All("input", "") {
		if name, ok := in.Attr("name"); ok {
			out[name] = in
		}
	}
	return out
}

var timerID = regexp.MustCompile(`^timer(\d+)$`)

// TimerIDs lists the N of every span with an id timerN, in document
// order.
func (n Node) TimerIDs() []int {
	var ids []int
	for _, s := range n.All("span", "") {
		if id, ok := s.Attr("id"); ok {
			if m := timerID.FindStringSubmatch(id); m != nil {
				v, _ := strconv.Atoi(m[1])
				ids = append(ids, v)
			}
		}
	}
	return ids
}

// Contiguous reports whether ids are 1, 2, … in order.
func Contiguous(ids []int) bool {
	for i, id := range ids {
		if id != i+1 {
			return false
		}
	}
	return true
}

// CheckLinks fails the test for an href="#" without "return false" in
// its onclick, and for a form nested in a form.
func CheckLinks(t *testing.T, n Node) {
	t.Helper()
	for _, a := range n.All("a", "") {
		if href, _ := a.Attr("href"); href == "#" {
			if onclick, _ := a.Attr("onclick"); !strings.Contains(onclick, "return false") {
				t.Errorf(`<a href="#"> without return false: %q (%q)`, a.Text(), onclick)
			}
		}
	}
	for _, f := range n.All("form", "") {
		if inner := f.All("form", ""); len(inner) > 0 {
			t.Errorf("a form nested in a form")
		}
	}
}
