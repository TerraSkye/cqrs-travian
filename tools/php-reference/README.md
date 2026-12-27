# PHP reference

The legacy TravianZ game (PHP 7.4 + MariaDB in Docker), run so the Go port's
screens can be compared with the pages it was ported from.

```bash
tools/php-reference/setup.sh                      # fresh install + player "Golden" (Roman, NW)
go run ./tools/php-reference fetch dorf1.php       # a logged-in page, to stdout
go run ./tools/php-reference state report          # put the game in a state first
docker compose -f tools/php-reference/docker-compose.yml down
```

`setup.sh` copies the legacy source (`$LEGACY_SRC`, default
`~/Downloads/Travianz-Legacy`) into `app/` (gitignored; the installer writes
its config there) and serves it on http://127.0.0.1:8088/. The database lives
in a tmpfs, so every `setup.sh` starts from a new world.

## Goldens

A screen's PHP golden is the raw page, checked in next to its test:

```bash
go run ./tools/php-reference fetch dorf1.php > screens/dorf1/testdata/php/dorf1.html
```

The test renders the Go screen for the same state (a fixture matching the PHP
player) and calls `htmltest.CompareGolden`. That compares the two pages'
skeletons (tags, ids, classes, link targets, labels; numbers masked) and
checks the remaining differences against the accepted ones in
`dorf1.html.diff`. Lines with `-` are in the PHP page only, `+` in ours only.
After a deliberate change (to the screen or a refetched golden):

```bash
GOLDEN_UPDATE=1 go test ./screens/dorf1
```

and review the `.diff` in the commit: it should only shrink as the port
catches up.

## States

A fresh install shows pages before anything happened. To compare a screen
after an action, put the PHP game in a state first, then fetch:

```bash
go run ./tools/php-reference state report
go run ./tools/php-reference fetch berichte.php > screens/reports/testdata/php/reports_unread.html
```

| State | What it does |
|-------|--------------|
| `rallypoint` | a rally point at level 1 (slot 39) |
| `troops` | 10 Legionnaires at home (and the rally point) |
| `queue` | a Woodcutter (slot 1) upgrade queued, through its build page |
| `plus` | the Plus account runs for a week (users.plus) |
| `medals` | week 1's medals by SQL: 2nd attacker (75) and the both-top-10 ribbon; [#2] in the note, [#1] twice in the description |
| `allimedals` | the alliance (as `alliance`) and its week 1 medals by SQL: 1st attacker (60) and the both-top-10 ribbon; [#2] in the notice, [#1] in the description |
| `report` | 10 Legionnaires raid the nearest oasis (a2b.php's forms), arrive at once: an unread report, the troops on their way back |

The states build on each other, and the database keeps them: rerun
`setup.sh` to start clean before fetching a golden. A state uses the game
where practical and SQL on the reference database (`docker compose exec db`)
for what would take game time. A browser runs the game's automation (arrivals,
battles, completions) from unx.js on every page; the state tool requests
`GameEngine/Automation.php` itself. The Go test renders the same state from a
fixture (e.g. `screens/reports/golden_test.go`).
