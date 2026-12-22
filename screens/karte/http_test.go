package karte

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
	"time"

	"cqrs-travian/engine/events"
	"cqrs-travian/engine/slices/world_map"
	"cqrs-travian/infra"
	"cqrs-travian/infra/htmltest"
	"cqrs-travian/world"

	"github.com/google/uuid"
	"github.com/gorilla/mux"
	cqrs "github.com/terraskye/eventsourcing"
	"github.com/terraskye/eventsourcing/memory"
	"github.com/terraskye/eventsourcing/projection"
)

// mapHarness serves the map of a world of radius 10 from the world_map
// read model.
type mapHarness struct {
	t      *testing.T
	router *mux.Router
	world  uuid.UUID
	grid   *world.World
}

const radius = 10

func newMapHarness(t *testing.T) *mapHarness {
	ctx, cancel := context.WithCancel(t.Context())
	t.Cleanup(cancel)
	es := memory.NewEventStore()
	ps := memory.NewProjectionStore()
	infra.SetProjectionStore(ps)
	bus := cqrs.NewQueryBus()
	cqrs.RegisterQueryHandlerFunc(bus, world_map.HandleQuery)
	cqrs.RegisterQueryHandlerFunc(bus, world_map.HandleClusterQuery)
	proc := world_map.NewProjector()
	d := projection.Definition{Name: world_map.ProjectionName, Handler: proc, EventTypes: proc.StreamFilter(), Reset: world_map.Reset, PollInterval: 10 * time.Millisecond, ClaimTTL: time.Second}
	go func() { _ = projection.NewRunner(d, es, ps).Run(ctx) }()

	w := uuid.New()
	res, err := es.Save(t.Context(), []cqrs.Envelope{{EventID: uuid.New(), StreamID: w.String(), Event: &events.WorldCreated{WorldID: w, MapSize: radius, Seed: 1}}}, cqrs.Any{})
	if err != nil {
		t.Fatal(err)
	}
	if err := infra.WaitForProjectionAt(t.Context(), world_map.ProjectionName, res.GlobalPosition); err != nil {
		t.Fatal(err)
	}
	router := mux.NewRouter()
	MakeHttpHandler(router.PathPrefix("/{worldId}").Subrouter(), nil, bus)
	return &mapHarness{t: t, router: router, world: w, grid: world.NewWorld(2*radius + 1)}
}

func (h *mapHarness) get(query string) string {
	h.t.Helper()
	rec := httptest.NewRecorder()
	h.router.ServeHTTP(rec, httptest.NewRequest("GET", "/"+h.world.String()+"/karte"+query, nil))
	if rec.Code != http.StatusOK {
		h.t.Fatalf("GET %s: %d %s", query, rec.Code, rec.Body)
	}
	body, _ := io.ReadAll(rec.Body)
	return string(body)
}

// id is the tile id of (x, y), wrapped into the world.
func (h *mapHarness) id(x, y int) int {
	c, _ := h.grid.GetCoordinate(x, y)
	return h.grid.Id(c)
}

// wrap brings an axis value into -radius..radius.
func wrap(v int) int {
	for v > radius {
		v -= 2*radius + 1
	}
	for v < -radius {
		v += 2*radius + 1
	}
	return v
}

// The page lays the 7x7 out as the legacy client does: area a_i_j and
// sprite i_i_j are i columns east and j rows north of the south-west
// corner, the rulers count x and y up from there; at the world's edge
// they wrap to the other side.
func TestMapPageLaysTheTilesOutAsTheClientDoes(t *testing.T) {
	h := newMapHarness(t)
	for _, centre := range [][2]int{{0, 0}, {-4, 6}, {radius, -radius}} {
		t.Run(fmt.Sprint(centre), func(t *testing.T) {
			doc := htmltest.Parse(t, h.get(fmt.Sprintf("?z=%d&c=a0", h.id(centre[0], centre[1]))))
			for i := 0; i < 7; i++ {
				x, y := wrap(centre[0]-3+i), wrap(centre[1]-3+i)
				if got := doc.ByID("mx" + strconv.Itoa(i)).Text(); got != strconv.Itoa(x) {
					t.Errorf("mx%d = %s, want %d", i, got, x)
				}
				if got := doc.ByID("my" + strconv.Itoa(i)).Text(); got != strconv.Itoa(y) {
					t.Errorf("my%d = %s, want %d", i, got, y)
				}
				for j := 0; j < 7; j++ {
					want := fmt.Sprintf("/%s/karte?d=%d&c=a0", h.world, h.id(centre[0]-3+i, centre[1]-3+j))
					if href, _ := doc.ByID(fmt.Sprintf("a_%d_%d", i, j)).Attr("href"); href != want {
						t.Errorf("a_%d_%d → %s, want %s", i, j, href, want)
					}
				}
			}
		})
	}
}

// A scroll answers the rectangle unx.js asks for (map_scroll: the corners
// from sf()/vf(), unwrapped) as ng[i][j], i columns east and j rows north
// of its south-west corner, wrapped across the world's edge.
func TestMapScrollAnswersTheRectangleAsked(t *testing.T) {
	h := newMapHarness(t)
	for name, c := range map[string]struct{ x, y, xx, yy int }{
		"one step north of 0|0, the next 7 rows prefetched": {3, 4, -3, 10},
		"a page east, across the edge":                      {radius + 3, -3, radius - 3, 3},
		"a page south, across the edge":                     {3, -radius - 2, -3, -radius - 8},
		"a jump to -4|6":                                    {-7, 3, -1, 9},
	} {
		t.Run(name, func(t *testing.T) {
			var ng [][][]any
			if err := json.Unmarshal([]byte(h.get(fmt.Sprintf("?f=k7&x=%d&y=%d&xx=%d&yy=%d", c.x, c.y, c.xx, c.yy))), &ng); err != nil {
				t.Fatal(err)
			}
			west, south := min(c.x, c.xx), min(c.y, c.yy)
			if len(ng) != 7 {
				t.Fatalf("%d columns", len(ng))
			}
			for i := range ng {
				if len(ng[i]) != 7 {
					t.Fatalf("column %d has %d tiles", i, len(ng[i]))
				}
				for j, tile := range ng[i] {
					x, y := int(tile[0].(float64)), int(tile[1].(float64))
					if x != wrap(west+i) || y != wrap(south+j) || tile[4] != fmt.Sprintf("d=%d&c=a0", h.id(west+i, south+j)) {
						t.Errorf("ng[%d][%d] = %v, want %d|%d", i, j, tile[:5], wrap(west+i), wrap(south+j))
					}
				}
			}
		})
	}
}
