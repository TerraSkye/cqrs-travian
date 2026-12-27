package statistics

import (
	"context"
	"cqrs-travian/engine/support"
	"cqrs-travian/infra"
	"slices"
	"strconv"

	"github.com/google/uuid"
)

// Ranking picks which of the player rankings a page shows.
type Ranking int

const (
	ByPopulation Ranking = iota // statistiken.php?id=1 (and 11-13 per tribe)
	ByAttack                    // id=31
	ByDefence                   // id=32
)

// Row is one line of a ranking page: the rank and the player.
type Row struct {
	Rank int
	Player
}

// PageQuery asks for one page of a player ranking: by default the page
// holding the viewer (Ranking.php:118-121), else the page holding Rank
// (?rank=, Ranking.php:133-135) or the player called Name (?name=,
// Ranking.php:136-138).
type PageQuery struct {
	WorldID  uuid.UUID
	Ranking  Ranking
	Tribe    support.Tribe // only players of this tribe when set (Ranking.php:323)
	ViewerID uuid.UUID
	Rank     int
	Name     string
}

func (q PageQuery) ID() []byte {
	return []byte(q.WorldID.String() + "|" + strconv.Itoa(int(q.Ranking)) + "|" + string(q.Tribe) + "|" + q.ViewerID.String() + "|" + strconv.Itoa(q.Rank) + "|" + q.Name)
}

// PageReadModel is a ranking page as the legacy template drew it.
type PageReadModel struct {
	Rows      []Row
	Start     int    // the first rank on the page: 1, 21, 41, …
	Total     int    // players in the ranking
	Highlight int    // the rank drawn with class="hl"; 0 for none
	NotFound  string // the name searched for and not found
	Viewer    *Row   // the viewer's own line, when ranked
}

// HasBack and HasForward follow ranksearch.tpl:18-26: no links while the
// ranking fits one page (count < 22 with the pad), else back when not on
// the first page and forward while ranks remain beyond the page.
func (rm PageReadModel) HasBack() bool { return rm.Total > PageSize && rm.Start != 1 }
func (rm PageReadModel) HasForward() bool {
	return rm.Total > PageSize && rm.Start+PageSize < rm.Total+1
}

// SearchValue prefills the rank box: the highlighted rank, else the page
// start (ranksearch.tpl:9).
func (rm PageReadModel) SearchValue() int {
	if rm.Highlight == 0 {
		return rm.Start
	}
	return rm.Highlight
}

func HandlePageQuery(ctx context.Context, query PageQuery) (*PageReadModel, error) {
	if err := infra.WaitForProjection(ctx, ProjectionName); err != nil {
		return nil, err
	}
	mu.Lock()
	defer mu.Unlock()
	w, ok := worlds[query.WorldID]
	if !ok {
		return &PageReadModel{Start: 1}, nil
	}
	w.rank()
	rows := w.rows(query.Ranking, query.Tribe)
	rm := &PageReadModel{Total: len(rows)}

	// searchRank(uid) gives the viewer's rank, 0 when unranked
	// (Ranking.php:200-215).
	search := 0
	for _, r := range rows {
		if r.PlayerID == query.ViewerID {
			search = r.Rank
			viewer := r
			rm.Viewer = &viewer
			break
		}
	}
	if query.Rank > 0 {
		// getStart clamps a rank past the end to the last one
		// (Ranking.php:168-170).
		search = min(query.Rank, len(rows))
	}
	rm.Start = pageStart(search)
	if query.Name != "" {
		found := false
		for _, r := range rows {
			if r.Name == query.Name {
				search, found = r.Rank, true
				break
			}
		}
		if found {
			rm.Start = pageStart(search)
		} else {
			// The name becomes the "search" and no row is highlighted; the
			// page stays where it was (overview.tpl:2-7, 40).
			rm.NotFound = query.Name
			search = 0
		}
	}
	rm.Highlight = search
	if rm.Start <= len(rows) {
		rm.Rows = append([]Row(nil), rows[rm.Start-1:min(rm.Start-1+PageSize, len(rows))]...)
	}
	return rm, nil
}

// pageStart is getStart (Ranking.php:163-178): the first rank of the page
// of 20 holding rank; 1 for rank 0.
func pageStart(rank int) int {
	multiplier := 1
	for rank > PageSize*multiplier {
		multiplier++
	}
	return PageSize*multiplier - (PageSize - 1)
}

// rows lists the ranking in order with its ranks; a tribe filter keeps
// the order and numbers the tribe's players from 1 (procRankRaceArray,
// Ranking.php:296-361).
func (w *worldState) rows(ranking Ranking, tribe support.Tribe) []Row {
	var ids []uuid.UUID
	switch ranking {
	case ByAttack:
		ids = w.byAttack
	case ByDefence:
		ids = w.byDefence
	default:
		ids = w.byPopulation
	}
	rows := make([]Row, 0, len(ids))
	for _, id := range ids {
		p := w.players[id]
		if tribe != "" && p.Tribe != tribe {
			continue
		}
		rows = append(rows, Row{Rank: len(rows) + 1, Player: p.Player})
	}
	return rows
}

// PlayerQuery asks for one player's figures and ranks.
type PlayerQuery struct {
	WorldID  uuid.UUID
	PlayerID uuid.UUID
}

func (q PlayerQuery) ID() []byte { return []byte(q.WorldID.String() + "|" + q.PlayerID.String()) }

type PlayerReadModel struct {
	Found bool
	Data  Player
	// Villages are the player's villages, most inhabitants first
	// (getProfileVillages: ORDER BY pop DESC).
	Villages []Village
}

func HandlePlayerQuery(ctx context.Context, query PlayerQuery) (*PlayerReadModel, error) {
	if err := infra.WaitForProjection(ctx, ProjectionName); err != nil {
		return nil, err
	}
	mu.Lock()
	defer mu.Unlock()
	w, ok := worlds[query.WorldID]
	if !ok {
		return &PlayerReadModel{}, nil
	}
	w.rank()
	p, ok := w.players[query.PlayerID]
	if !ok || !p.joined {
		return &PlayerReadModel{}, nil
	}
	rm := &PlayerReadModel{Found: true, Data: p.Player}
	for _, id := range w.villagesByPopulation {
		if v := w.villages[id]; v.PlayerID == query.PlayerID {
			rm.Villages = append(rm.Villages, v.Village)
		}
	}
	return rm, nil
}

// Top10Query asks for the top-10 boxes (Templates/Ranking/player_top10.tpl).
type Top10Query struct {
	WorldID  uuid.UUID
	ViewerID uuid.UUID
}

func (q Top10Query) ID() []byte { return []byte(q.WorldID.String() + "|" + q.ViewerID.String()) }

// Top10ReadModel holds the three boxes this port can fill. Each viewer row
// has the viewer's place in that box, 0 when outside the ten (the legacy's
// "?", player_top10.tpl:2, 36-39, 55).
type Top10ReadModel struct {
	Attackers, Defenders, Raiders           []Row
	ViewerAttack, ViewerDefence, ViewerRaid *Row
}

func HandleTop10Query(ctx context.Context, query Top10Query) (*Top10ReadModel, error) {
	if err := infra.WaitForProjection(ctx, ProjectionName); err != nil {
		return nil, err
	}
	mu.Lock()
	defer mu.Unlock()
	rm := &Top10ReadModel{}
	w, ok := worlds[query.WorldID]
	if !ok {
		return rm, nil
	}
	w.rank()
	// ORDER BY ap DESC, id DESC LIMIT 10 (player_top10.tpl:9, 70, 176):
	// the week's points.
	rm.Attackers, rm.ViewerAttack = w.top10(query.ViewerID, func(p *playerState) int64 { return p.WeekAttack })
	rm.Defenders, rm.ViewerDefence = w.top10(query.ViewerID, func(p *playerState) int64 { return p.WeekDefence })
	rm.Raiders, rm.ViewerRaid = w.top10(query.ViewerID, func(p *playerState) int64 { return p.RaidedResources })
	return rm, nil
}

// AllianceTop10Query asks for the week's alliance top 10s the weekly
// medals go by (Automation::medals: alidata ORDER BY ap/dp/RR DESC, id
// DESC LIMIT 10).
type AllianceTop10Query struct {
	WorldID uuid.UUID
}

func (q AllianceTop10Query) ID() []byte { return []byte(q.WorldID.String()) }

type AllianceTop10ReadModel struct {
	Attackers, Defenders, Robbers []Alliance
}

func HandleAllianceTop10Query(ctx context.Context, query AllianceTop10Query) (*AllianceTop10ReadModel, error) {
	if err := infra.WaitForProjection(ctx, ProjectionName); err != nil {
		return nil, err
	}
	mu.Lock()
	defer mu.Unlock()
	rm := &AllianceTop10ReadModel{}
	w, ok := worlds[query.WorldID]
	if !ok {
		return rm, nil
	}
	top := func(points func(*Alliance) int64) []Alliance {
		list := make([]*Alliance, 0, len(w.allies))
		for _, a := range w.allies {
			list = append(list, a)
		}
		slices.SortFunc(list, func(a, b *Alliance) int {
			return cmp3(points(b)-points(a), int64(b.seq-a.seq), 0)
		})
		var out []Alliance
		for _, a := range list[:min(10, len(list))] {
			out = append(out, *a)
		}
		return out
	}
	rm.Attackers = top(func(a *Alliance) int64 { return a.WeekAttack })
	rm.Defenders = top(func(a *Alliance) int64 { return a.WeekDefence })
	rm.Robbers = top(func(a *Alliance) int64 { return a.RaidedResources })
	return rm, nil
}

func (w *worldState) top10(viewer uuid.UUID, points func(*playerState) int64) ([]Row, *Row) {
	ids := make([]uuid.UUID, 0, len(w.players))
	for id, p := range w.players {
		if p.joined {
			ids = append(ids, id)
		}
	}
	ids = w.sorted(ids, func(a, b *playerState) int {
		return cmp3(points(b)-points(a), int64(b.joinSeq-a.joinSeq), 0)
	})
	var top []Row
	var own *Row
	for i, id := range ids {
		row := Row{Rank: i + 1, Player: w.players[id].Player}
		if i < 10 {
			top = append(top, row)
		}
		if id == viewer {
			own = &row
			if i >= 10 {
				own.Rank = 0
			}
		}
	}
	return top, own
}

// VillageRow is one line of the village ranking, with its owner's name.
type VillageRow struct {
	Village
	OwnerName string
}

// VillagePageQuery asks for a page of the village ranking (statistiken.php
// ?id=2): the page holding the viewer's active village (Ranking.php:89-92),
// else Rank or the village called Name (Ranking.php:150-158).
type VillagePageQuery struct {
	WorldID   uuid.UUID
	VillageID uuid.UUID
	Rank      int
	Name      string
}

func (q VillagePageQuery) ID() []byte {
	return []byte(q.WorldID.String() + "|" + q.VillageID.String() + "|" + strconv.Itoa(q.Rank) + "|" + q.Name)
}

type VillagePageReadModel struct {
	Rows      []VillageRow
	Start     int
	Total     int
	Highlight int
	NotFound  string
}

func (rm VillagePageReadModel) HasBack() bool { return rm.Total > PageSize && rm.Start != 1 }
func (rm VillagePageReadModel) HasForward() bool {
	return rm.Total > PageSize && rm.Start+PageSize < rm.Total+1
}
func (rm VillagePageReadModel) SearchValue() int {
	if rm.Highlight == 0 {
		return rm.Start
	}
	return rm.Highlight
}

func HandleVillagePageQuery(ctx context.Context, query VillagePageQuery) (*VillagePageReadModel, error) {
	if err := infra.WaitForProjection(ctx, ProjectionName); err != nil {
		return nil, err
	}
	mu.Lock()
	defer mu.Unlock()
	w, ok := worlds[query.WorldID]
	if !ok {
		return &VillagePageReadModel{Start: 1}, nil
	}
	w.rank()
	rows := make([]VillageRow, 0, len(w.villagesByPopulation))
	for _, id := range w.villagesByPopulation {
		v := w.villages[id]
		rows = append(rows, VillageRow{Village: v.Village, OwnerName: w.players[v.PlayerID].Name})
	}
	rm := &VillagePageReadModel{Total: len(rows)}
	search := 0
	for _, r := range rows {
		if r.VillageID == query.VillageID {
			search = r.Rank
			break
		}
	}
	if query.Rank > 0 {
		search = min(query.Rank, len(rows))
	}
	rm.Start = pageStart(search)
	if query.Name != "" {
		found := false
		for _, r := range rows {
			if r.Name == query.Name {
				search, found = r.Rank, true
				break
			}
		}
		if found {
			rm.Start = pageStart(search)
		} else {
			rm.NotFound = query.Name
			search = 0
		}
	}
	rm.Highlight = search
	if rm.Start <= len(rows) {
		rm.Rows = append([]VillageRow(nil), rows[rm.Start-1:min(rm.Start-1+PageSize, len(rows))]...)
	}
	return rm, nil
}

// GeneralQuery asks for the world's figures (Templates/Ranking/general.tpl):
// registered players, per tribe.
type GeneralQuery struct {
	WorldID uuid.UUID
}

func (q GeneralQuery) ID() []byte { return []byte(q.WorldID.String()) }

type GeneralReadModel struct {
	Players  int
	Romans   int
	Teutons  int
	Gauls    int
	Villages int
}

func HandleGeneralQuery(ctx context.Context, query GeneralQuery) (*GeneralReadModel, error) {
	if err := infra.WaitForProjection(ctx, ProjectionName); err != nil {
		return nil, err
	}
	mu.RLock()
	defer mu.RUnlock()
	rm := &GeneralReadModel{}
	w, ok := worlds[query.WorldID]
	if !ok {
		return rm, nil
	}
	for _, p := range w.players {
		if !p.joined {
			continue
		}
		rm.Players++
		rm.Villages += p.Villages
		switch p.Tribe {
		case support.Roman:
			rm.Romans++
		case support.Teutons:
			rm.Teutons++
		case support.Gual:
			rm.Gauls++
		}
	}
	return rm, nil
}
