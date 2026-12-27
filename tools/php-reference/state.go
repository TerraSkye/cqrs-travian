package main

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strings"
	"time"

	"cqrs-travian/engine/support"

	"golang.org/x/net/html"
)

// States put the golden player's game in a known state after the install,
// so pages can be fetched as they look once something has happened. They
// build on each other (report needs troops, troops a rally point) and each
// applies what it needs first; the database only resets with setup.sh.
//
// A state uses the game itself where that is practical (queueing a
// building through its link, sending troops through a2b.php's two forms)
// and SQL on the reference's database for what would otherwise take game
// time: a finished building, trained troops, an arrival.
var states = map[string]struct {
	doc   string
	apply func(*client) error
}{
	"rallypoint": {"a rally point at level 1 (slot 39)", (*client).rallyPoint},
	"troops":     {"10 Legionnaires at home, with the rally point", (*client).troops},
	"queue":      {"a Woodcutter (slot 1) upgrade queued", (*client).queue},
	"report":     {"a raid on the nearest oasis arrived: an unread report, the troops on their way back", (*client).report},
	"alliance":   {"the golden player founded alliance " + AllianceTag + " (" + AllianceName + ") through the Embassy's form, with the town", (*client).alliance},
	"plus":       {"the golden player's Plus account runs for a week", (*client).plus},
	"allimedals": {"the alliance's week 1 medals by SQL: 1st attacker (60 points) and the both-top-10 ribbon; the notice shows [#2], the description [#1], with the alliance", (*client).allianceMedals},
	"medals":     {"week 1's medals: the golden player 2nd attacker (75 points) and in both top 10s; the note shows [#2], the description [#1]", (*client).medals},
	"town":       {"the Main Building at 3 and a level 1 Warehouse, Granary, Barracks, Marketplace, Academy, Embassy and Cranny (slots 19-25), with the rally point", (*client).town},
}

// medals gives the golden player two medals of week 1, as the weekly
// job writes them (Automation::medals): id 1 the 2nd attacker of the week
// with 75 points, id 2 the ribbon for the top 10 of both attackers and
// defenders; the profile's note (desc1) holds [#2], the description
// (desc2) "Medal [#1] and [#1]".
func (c *client) medals() error {
	uid := "(SELECT id FROM s1_users WHERE username = '" + playerName + "')"
	return sql("INSERT INTO s1_medal (id, userid, categorie, plaats, week, points, img) VALUES" +
		" (1, " + uid + ", 1, 2, 1, '75', 't2_2'), (2, " + uid + ", 5, 0, 1, '', 't220_1');" +
		" UPDATE s1_users SET desc1 = '[#2]', desc2 = 'Medal [#1] and [#1]' WHERE username = '" + playerName + "'")
}

// allianceMedals founds the alliance and gives it two medals of week 1,
// as the weekly job writes them (allimedal): id 1 the 1st attacker with
// 60 points, id 2 the ribbon for the top 10 of both; the notice holds
// [#2], the description "Top [#1]".
func (c *client) allianceMedals() error {
	if err := c.alliance(); err != nil {
		return err
	}
	aid := "(SELECT alliance FROM s1_users WHERE username = '" + playerName + "')"
	return sql("INSERT INTO s1_allimedal (id, allyid, categorie, plaats, week, points, img) VALUES" +
		" (1, " + aid + ", 1, 1, 1, 60, 'a2_1'), (2, " + aid + ", 5, 0, 1, 0, 't220_1');" +
		" UPDATE s1_alidata SET notice = '[#2]', `desc` = 'Top [#1]' WHERE id = " + aid)
}

// plus starts the Plus account (users.plus is when it ends).
func (c *client) plus() error {
	return sql("UPDATE s1_users SET plus = UNIX_TIMESTAMP() + 7*86400 WHERE username = '" + playerName + "'")
}

// TownSlots are the buildings `state town` puts up, by slot; the Go
// fixture (screens/golden.Town) builds the same village.
var TownSlots = []struct {
	Slot  int
	Type  support.BuildingType
	Level int
}{
	{19, support.Warehouse, 1}, {20, support.Granary, 1}, {21, support.Barracks, 1}, {22, support.Marketplace, 1},
	{23, support.Academy, 1}, {24, support.Embassy, 1}, {25, support.Cranny, 1}, {26, support.MainBuilding, 3},
}

// town puts the buildings up as finished builds would: the levels, the
// population they add, and the Warehouse's and Granary's capacity
// (vdata.maxstore, maxcrop: bid10/bid11 level 1, 1200).
func (c *client) town() error {
	if err := c.rallyPoint(); err != nil {
		return err
	}
	level, err := sqlValue("SELECT f19 FROM s1_fdata WHERE vref = " + village)
	if err != nil || level != "0" {
		return err
	}
	var set []string
	pop := 0
	for _, b := range TownSlots {
		gid := legacyIDs[b.Type]
		set = append(set, fmt.Sprintf("f%d = %d, f%dt = %d", b.Slot, b.Level, b.Slot, gid))
		pop += support.Population(b.Type, b.Level)
	}
	pop -= support.Population(support.MainBuilding, 1) // already counted at the install
	return sql("UPDATE s1_fdata SET " + strings.Join(set, ", ") + " WHERE vref = " + village +
		fmt.Sprintf("; UPDATE s1_vdata SET pop = pop + %d, maxstore = 1200, maxcrop = 1200 WHERE wref = ", pop) + village)
}

// AllianceTag and AllianceName are the alliance `state alliance` founds;
// the Go fixture (screens/golden.Alliance) founds the same one.
const (
	AllianceTag  = "GOLD"
	AllianceName = "Golden Alliance"
)

// alliance founds the alliance through the Embassy's form (18_create.tpl,
// ft=ali1, handled by build.php). Founding takes the Embassy at level 3;
// it stands there only for the founding, so the town's pages stay as they
// were, and the alliance keeps level 3's member limit (bid18: 3).
func (c *client) alliance() error {
	if err := c.town(); err != nil {
		return err
	}
	member, err := sqlValue("SELECT alliance FROM s1_users WHERE username = '" + playerName + "'")
	if err != nil || member != "0" {
		return err
	}
	if err := sql("UPDATE s1_fdata SET f24 = 3 WHERE vref = " + village); err != nil {
		return err
	}
	_, err = c.postDoc("/build.php", url.Values{"ft": {"ali1"}, "ally1": {AllianceTag}, "ally2": {AllianceName}, "s1": {"ok"}})
	if err := errors.Join(err, sql("UPDATE s1_fdata SET f24 = 1 WHERE vref = "+village)); err != nil {
		return err
	}
	if member, err = sqlValue("SELECT alliance FROM s1_users WHERE username = '" + playerName + "'"); err != nil || member == "0" {
		return errors.Join(err, fmt.Errorf("the Embassy's form founded no alliance"))
	}
	return nil
}

// legacyIDs are the legacy gids (f<n>t) of the buildings TownSlots uses.
var legacyIDs = map[support.BuildingType]int{
	support.Warehouse: 10, support.Granary: 11, support.MainBuilding: 15, support.Marketplace: 17,
	support.Embassy: 18, support.Barracks: 19, support.Academy: 22, support.Cranny: 23,
}

func stateNames() []string {
	var names []string
	for n := range states {
		names = append(names, n)
	}
	sort.Strings(names)
	return names
}

func (c *client) state(name string) error {
	s, ok := states[name]
	if !ok {
		return fmt.Errorf("unknown state %q, want one of %s", name, strings.Join(stateNames(), ", "))
	}
	if err := c.login(); err != nil {
		return err
	}
	if err := s.apply(c); err != nil {
		return fmt.Errorf("state %s: %w", name, err)
	}
	fmt.Fprintf(os.Stderr, "state %s: %s\n", name, s.doc)
	return nil
}

// village is the golden player's village (vdata.wref), by SQL.
const village = "(SELECT wref FROM s1_vdata WHERE owner = (SELECT id FROM s1_users WHERE username = '" + playerName + "'))"

// rallyPoint builds the rally point at level 1, with the population it
// adds (bid16 level 1: 1), as a finished build would.
func (c *client) rallyPoint() error {
	level, err := sqlValue("SELECT f39 FROM s1_fdata WHERE vref = " + village)
	if err != nil || level != "0" {
		return err
	}
	return sql("UPDATE s1_fdata SET f39 = 1, f39t = 16 WHERE vref = " + village + "; UPDATE s1_vdata SET pop = pop + 1 WHERE wref = " + village)
}

func (c *client) troops() error {
	if err := c.rallyPoint(); err != nil {
		return err
	}
	return sql("UPDATE s1_units SET u1 = 10 WHERE vref = " + village)
}

// queue follows the upgrade link of the Woodcutter's build page
// (upgrade.tpl: dorf1.php?a=1&c=<checker>).
func (c *client) queue() error {
	page, err := c.get("/build.php?id=1")
	if err != nil {
		return err
	}
	link := regexp.MustCompile(`href="(dorf1\.php\?a=1&(?:amp;)?c=[^"]+)"`).FindStringSubmatch(page)
	if link == nil {
		return fmt.Errorf("no upgrade link on build.php?id=1 (already queued, or not enough resources?)")
	}
	_, err = c.get("/" + html.UnescapeString(link[1]))
	return err
}

// report raids the oasis nearest the village with the Legionnaires,
// through a2b.php's form and its confirmation, then has them arrive now and
// runs the game's automation, which fights the battle and files the report.
func (c *client) report() error {
	if err := c.troops(); err != nil {
		return err
	}
	oasis, err := sqlValue("SELECT w.id FROM s1_wdata w, s1_wdata v WHERE v.id = " + village +
		" AND w.oasistype > 0 ORDER BY (w.x - v.x) * (w.x - v.x) + (w.y - v.y) * (w.y - v.y) LIMIT 1")
	if err != nil {
		return err
	}
	// The send form, filled in: the troops, raid (c=4), the target.
	doc, err := c.getDoc("/a2b.php?z=" + oasis + "&o")
	if err != nil {
		return err
	}
	form, err := formValues(doc, func(n *html.Node) bool { return attr(n, "name") == "snd" })
	if err != nil {
		return fmt.Errorf("a2b.php form: %w", err)
	}
	form.Set("t1", "10")
	form.Set("c", "4")
	form.Set("s1", "ok")
	// The confirmation (attack.tpl), sent as shown.
	doc, err = c.postDoc("/a2b.php", form)
	if err != nil {
		return err
	}
	confirm, err := formValues(doc, func(*html.Node) bool { return true })
	if err != nil {
		return fmt.Errorf("a2b.php confirmation: %w", err)
	}
	confirm.Set("s1", "ok")
	if _, err := c.postDoc("/a2b.php", confirm); err != nil {
		return err
	}
	// Arrive now, and run the game's automation (what unx.js requests on
	// every page in a browser) to fight it and file the report.
	if err := sql("UPDATE s1_movement SET endtime = UNIX_TIMESTAMP() - 1 WHERE `from` = " + village + " AND proc = 0"); err != nil {
		return err
	}
	time.Sleep(1100 * time.Millisecond)
	if err := c.automation(); err != nil {
		return err
	}
	n, err := sqlValue("SELECT COUNT(*) FROM s1_ndata WHERE uid = (SELECT id FROM s1_users WHERE username = '" + playerName + "')")
	if err != nil {
		return err
	}
	if n == "0" {
		return fmt.Errorf("the raid filed no report")
	}
	return nil
}

// automation runs the game's automation once: completions, arrivals,
// battles. A browser requests it from every page (unx.js automation()); a
// client fetching pages has to ask for it.
func (c *client) automation() error {
	_, err := c.get("/GameEngine/Automation.php")
	return err
}

func (c *client) get(path string) (string, error) {
	resp, err := c.http.Get(c.base + path)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	b, err := io.ReadAll(resp.Body)
	return string(b), err
}

func (c *client) getDoc(path string) (*html.Node, error) {
	page, err := c.get(path)
	if err != nil {
		return nil, err
	}
	return html.Parse(strings.NewReader(page))
}

func (c *client) postDoc(path string, form url.Values) (*html.Node, error) {
	resp, err := c.http.PostForm(c.base+path, form)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	return html.Parse(resp.Body)
}

// sql runs statements on the reference's database, in its container.
func sql(statements string) error {
	_, err := mariadb(statements)
	return err
}

// sqlValue is the single value a query returns.
func sqlValue(query string) (string, error) {
	out, err := mariadb(query)
	return strings.TrimSpace(out), err
}

func mariadb(statements string) (string, error) {
	_, self, _, _ := runtime.Caller(0)
	cmd := exec.Command("docker", "compose", "-f", filepath.Join(filepath.Dir(self), "docker-compose.yml"),
		"exec", "-T", "db", "mariadb", "-utravian", "-ptravian", "travian", "--batch", "--skip-column-names", "-e", statements)
	var out, errb bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errb
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("mariadb: %v: %s", err, errb.String())
	}
	return out.String(), nil
}
