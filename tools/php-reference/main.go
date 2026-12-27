// Command php-reference drives the legacy PHP game (TravianZ, run by the
// docker-compose.yml next to this file) to produce goldens: the pages the
// Go port's screens are compared with.
//
//	go run ./tools/php-reference install          # installer + one registered player
//	go run ./tools/php-reference fetch dorf1.php  # a logged-in page, to stdout
//	go run ./tools/php-reference state report     # put the game in a state (see state.go)
//
// See README.md for the whole flow.
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"os"
	"strings"
	"time"

	"golang.org/x/net/html"
)

// The player the goldens are fetched as. The Go side's fixtures use the same
// name and tribe, so the pages differ only where the worlds do.
const (
	playerName  = "Golden"
	playerPass  = "golden123"
	playerEmail = "golden@example.invalid"
	playerTribe = "1" // Romans
	playerQuad  = "1" // north-west
)

func main() {
	base := flag.String("base", "http://127.0.0.1:8088", "where the PHP reference is served")
	flag.Usage = func() {
		fmt.Fprintln(os.Stderr, "usage: php-reference [-base URL] install | fetch <page.php?query> [form-urlencoded POST body] | state <"+strings.Join(stateNames(), "|")+">")
		flag.PrintDefaults()
	}
	flag.Parse()

	c, err := newClient(*base)
	if err == nil {
		switch flag.Arg(0) {
		case "install":
			err = c.install()
		case "fetch":
			switch flag.NArg() {
			case 2:
				err = c.fetch(flag.Arg(1), os.Stdout)
			case 3:
				// A page that answers a form, e.g. the combat simulator's
				// result: fetch warsim.php 'a1_v=1&a2_v1=1&a1_1=100'.
				err = c.fetchPost(flag.Arg(1), flag.Arg(2), os.Stdout)
			default:
				flag.Usage()
				os.Exit(2)
			}
		case "state":
			if flag.NArg() != 2 {
				flag.Usage()
				os.Exit(2)
			}
			err = c.state(flag.Arg(1))
		default:
			flag.Usage()
			os.Exit(2)
		}
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "php-reference:", err)
		os.Exit(1)
	}
}

type client struct {
	base string
	http *http.Client
}

func newClient(base string) (*client, error) {
	jar, err := cookiejar.New(nil)
	if err != nil {
		return nil, err
	}
	return &client{
		base: strings.TrimRight(base, "/"),
		http: &http.Client{Jar: jar, Timeout: 10 * time.Minute},
	}, nil
}

// install runs the four installer steps (configuration, tables, world data,
// system accounts) and registers the golden player.
func (c *client) install() error {
	if err := c.waitUp(); err != nil {
		return err
	}

	// 1. Configuration: every field at the installer's own default, except
	// the database and where the game is served.
	cfg, err := c.formDefaults("/install/index.php?s=1")
	if err != nil {
		return fmt.Errorf("config form: %w", err)
	}
	host := c.base + "/"
	for k, v := range map[string]string{
		"sserver": "db", "sport": "3306", "suser": "travian", "spass": "travian", "sdb": "travian",
		"servername": "Golden", "domain": host, "homepage": host, "server": host,
		"activate": "false", // no e-mail activation
		// Started today at midnight. Not yesterday: Account.php compares
		// "d.m.Y" dates as strings, which a month boundary gets wrong.
		"start_date": time.Now().Format("02.01.2006"),
		"start_time": "00:00",
	} {
		cfg.Set(k, v)
	}
	if err := c.step("configuration", "/install/process.php", cfg, "s=2"); err != nil {
		return err
	}

	// 2. Tables, 3. world data.
	if err := c.step("tables", "/install/process.php", url.Values{"substruc": {"1"}}, "s=3"); err != nil {
		return err
	}
	if err := c.step("world data", "/install/process.php", url.Values{"subwdata": {"1"}}, "s=4"); err != nil {
		return err
	}

	// 4. Multihunter and Support; no admin player.
	accounts := url.Values{
		"mhpw": {"multihunter"}, "spw": {"support"},
		"admin_rank": {"false"}, "admin_support_msgs": {"false"}, "admin_raidable": {"false"},
	}
	if err := c.step("accounts", "/install/include/accounts.php", accounts, "s=5"); err != nil {
		return err
	}

	// The golden player.
	signup := url.Values{
		"ft": {"a1"}, "invited": {""},
		"name": {playerName}, "email": {playerEmail}, "pw": {playerPass},
		"vid": {playerTribe}, "kid": {playerQuad}, "agb": {"1"},
	}
	if err := c.post("/anmelden.php", signup); err != nil {
		return fmt.Errorf("signup: %w", err)
	}
	if err := c.login(); err != nil {
		return err
	}
	fmt.Fprintf(os.Stderr, "installed; player %s / %s\n", playerName, playerPass)
	return nil
}

// fetch logs in and writes the page to w.
func (c *client) fetch(page string, w io.Writer) error {
	if err := c.login(); err != nil {
		return err
	}
	resp, err := c.http.Get(c.base + "/" + strings.TrimLeft(page, "/"))
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("%s: %s", page, resp.Status)
	}
	if strings.Contains(resp.Request.URL.Path, "login.php") {
		return fmt.Errorf("%s: redirected to the login", page)
	}
	_, err = io.Copy(w, resp.Body)
	return err
}

// fetchPost is fetch for the answer to a form posted as body
// (form-urlencoded).
func (c *client) fetchPost(page, body string, w io.Writer) error {
	if err := c.login(); err != nil {
		return err
	}
	form, err := url.ParseQuery(body)
	if err != nil {
		return err
	}
	resp, err := c.http.PostForm(c.base+"/"+strings.TrimLeft(page, "/"), form)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("%s: %s", page, resp.Status)
	}
	_, err = io.Copy(w, resp.Body)
	return err
}

func (c *client) login() error {
	form := url.Values{"ft": {"a4"}, "user": {playerName}, "pw": {playerPass}, "s1": {"login"}, "w": {"1280:1024"}}
	resp, err := c.http.PostForm(c.base+"/login.php", form)
	if err != nil {
		return err
	}
	resp.Body.Close()
	if !strings.Contains(resp.Request.URL.Path, "dorf1.php") {
		return fmt.Errorf("login as %s landed on %s, not dorf1.php: run install first", playerName, resp.Request.URL)
	}
	return nil
}

// step posts an installer form and checks it redirected to the next step
// (want, e.g. "s=3") rather than back with an error.
func (c *client) step(name, path string, form url.Values, want string) error {
	fmt.Fprintf(os.Stderr, "installer: %s\n", name)
	resp, err := c.http.PostForm(c.base+path, form)
	if err != nil {
		return fmt.Errorf("%s: %w", name, err)
	}
	body, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	q := resp.Request.URL.RawQuery
	if !strings.Contains(q, want) || strings.Contains(q, "err=") || strings.Contains(q, "c=1") {
		return fmt.Errorf("%s: ended on %s, want %s\n%s", name, resp.Request.URL, want, snippet(body))
	}
	return nil
}

func (c *client) post(path string, form url.Values) error {
	resp, err := c.http.PostForm(c.base+path, form)
	if err != nil {
		return err
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("%s: %s", path, resp.Status)
	}
	return nil
}

func (c *client) waitUp() error {
	deadline := time.Now().Add(time.Minute)
	for {
		resp, err := c.http.Get(c.base + "/install/index.php")
		if err == nil {
			resp.Body.Close()
			if resp.StatusCode == http.StatusOK {
				return nil
			}
		}
		if time.Now().After(deadline) {
			return fmt.Errorf("%s not up after a minute (docker compose up?): %v", c.base, err)
		}
		time.Sleep(time.Second)
	}
}

// formDefaults reads the first form on the page and returns what a browser
// would submit untouched: text and hidden inputs, checked radios and
// checkboxes, and each select's selected (or first) option.
func (c *client) formDefaults(path string) (url.Values, error) {
	resp, err := c.http.Get(c.base + path)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	doc, err := html.Parse(resp.Body)
	if err != nil {
		return nil, err
	}
	return formValues(doc, func(n *html.Node) bool { return n.Data == "form" })
}

// formValues is what a browser would submit untouched from the first form
// in doc that match accepts.
func formValues(doc *html.Node, match func(*html.Node) bool) (url.Values, error) {
	form := find(doc, func(n *html.Node) bool { return n.Data == "form" && match(n) })
	if form == nil {
		return nil, errors.New("no form")
	}

	vals := url.Values{}
	walk(form, func(n *html.Node) {
		name := attr(n, "name")
		if name == "" {
			return
		}
		switch n.Data {
		case "input":
			switch strings.ToLower(attr(n, "type")) {
			case "radio", "checkbox":
				if hasAttr(n, "checked") {
					vals.Add(name, attr(n, "value"))
				}
			case "submit", "button", "image", "reset":
			default:
				vals.Set(name, attr(n, "value"))
			}
		case "select":
			var first, selected *html.Node
			walk(n, func(o *html.Node) {
				if o.Data != "option" {
					return
				}
				if first == nil {
					first = o
				}
				if selected == nil && hasAttr(o, "selected") {
					selected = o
				}
			})
			if selected == nil {
				selected = first
			}
			if selected != nil {
				v, ok := attrOK(selected, "value")
				if !ok {
					v = strings.TrimSpace(text(selected))
				}
				vals.Set(name, v)
			}
		case "textarea":
			vals.Set(name, text(n))
		}
	})
	// The submit button's name is what process.php dispatches on.
	walk(form, func(n *html.Node) {
		if n.Data == "input" && strings.EqualFold(attr(n, "type"), "hidden") && strings.HasPrefix(attr(n, "name"), "sub") {
			vals.Set(attr(n, "name"), "1")
		}
	})
	return vals, nil
}

func walk(n *html.Node, fn func(*html.Node)) {
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		if c.Type == html.ElementNode {
			fn(c)
		}
		walk(c, fn)
	}
}

func find(n *html.Node, match func(*html.Node) bool) *html.Node {
	var out *html.Node
	walk(n, func(c *html.Node) {
		if out == nil && match(c) {
			out = c
		}
	})
	return out
}

func attrOK(n *html.Node, key string) (string, bool) {
	for _, a := range n.Attr {
		if a.Key == key {
			return a.Val, true
		}
	}
	return "", false
}

func attr(n *html.Node, key string) string { v, _ := attrOK(n, key); return v }

func hasAttr(n *html.Node, key string) bool { _, ok := attrOK(n, key); return ok }

func text(n *html.Node) string {
	var b strings.Builder
	var rec func(*html.Node)
	rec = func(n *html.Node) {
		if n.Type == html.TextNode {
			b.WriteString(n.Data)
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			rec(c)
		}
	}
	rec(n)
	return b.String()
}

func snippet(b []byte) string {
	s := strings.TrimSpace(string(b))
	if len(s) > 600 {
		s = s[:600] + "…"
	}
	return s
}
