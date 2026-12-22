package karte

import (
	"context"
	"encoding/json"
	"io"
	"strconv"

	"github.com/a-h/templ"
)

// hotspot is one clickable tile of the 7x7 map overlay (Templates/Map/
// mapview.tpl's #map_overlay): the row and column in the grid and the
// polygon the legacy client drew over it.
type hotspot struct {
	Row, Col int
	Coords   string
}

// hotspots are the 49 tile polygons of the small map, row-major, as the
// legacy mapview.tpl laid them out.
var hotspots = []hotspot{
	{0, 0, "53,137,90,157,53,177,16,157"},
	{0, 1, "89,117,126,137,89,157,52,137"},
	{0, 2, "125,97,162,117,125,137,88,117"},
	{0, 3, "161,77,198,97,161,117,124,97"},
	{0, 4, "197,57,234,77,197,97,160,77"},
	{0, 5, "233,37,270,57,233,77,196,57"},
	{0, 6, "269,17,306,37,269,57,232,37"},
	{1, 0, "90,157,127,177,90,197,53,177"},
	{1, 1, "126,137,163,157,126,177,89,157"},
	{1, 2, "162,117,199,137,162,157,125,137"},
	{1, 3, "198,97,235,117,198,137,161,117"},
	{1, 4, "234,77,271,97,234,117,197,97"},
	{1, 5, "270,57,307,77,270,97,233,77"},
	{1, 6, "306,37,343,57,306,77,269,57"},
	{2, 0, "127,177,164,197,127,217,90,197"},
	{2, 1, "163,157,200,177,163,197,126,177"},
	{2, 2, "199,137,236,157,199,177,162,157"},
	{2, 3, "235,117,272,137,235,157,198,137"},
	{2, 4, "271,97,308,117,271,137,234,117"},
	{2, 5, "307,77,344,97,307,117,270,97"},
	{2, 6, "343,57,380,77,343,97,306,77"},
	{3, 0, "164,197,201,217,164,237,127,217"},
	{3, 1, "200,177,237,197,200,217,163,197"},
	{3, 2, "236,157,273,177,236,197,199,177"},
	{3, 3, "272,137,309,157,272,177,235,157"},
	{3, 4, "308,117,345,137,308,157,271,137"},
	{3, 5, "344,97,381,117,344,137,307,117"},
	{3, 6, "380,77,417,97,380,117,343,97"},
	{4, 0, "201,217,238,237,201,257,164,237"},
	{4, 1, "237,197,274,217,237,237,200,217"},
	{4, 2, "273,177,310,197,273,217,236,197"},
	{4, 3, "309,157,346,177,309,197,272,177"},
	{4, 4, "345,137,382,157,345,177,308,157"},
	{4, 5, "381,117,418,137,381,157,344,137"},
	{4, 6, "417,97,454,117,417,137,380,117"},
	{5, 0, "238,237,275,257,238,277,201,257"},
	{5, 1, "274,217,311,237,274,257,237,237"},
	{5, 2, "310,197,347,217,310,237,273,217"},
	{5, 3, "346,177,383,197,346,217,309,197"},
	{5, 4, "382,157,419,177,382,197,345,177"},
	{5, 5, "418,137,455,157,418,177,381,157"},
	{5, 6, "454,117,491,137,454,157,417,137"},
	{6, 0, "275,257,312,277,275,297,238,277"},
	{6, 1, "311,237,348,257,311,277,274,257"},
	{6, 2, "347,217,384,237,347,257,310,237"},
	{6, 3, "383,197,420,217,383,237,346,217"},
	{6, 4, "419,177,456,197,419,217,382,197"},
	{6, 5, "455,157,492,177,455,197,418,177"},
	{6, 6, "491,137,528,157,491,177,454,157"},
}

// mapScript is the inline script the legacy client (unx.js's map_init)
// reads: the navigation tile ids, the tile cluster as positional tuples,
// the centre and the world radius. Everything in it is numbers or JSON
// that encoding/json escapes, so it is safe to emit raw.
func mapScript(d karteResponse) string {
	tiles, _ := json.Marshal(d.Tiles)
	return `
var text_k = {};
text_k.details = 'Details';
text_k.spieler = 'Player';
text_k.einwohner = 'Population';
text_k.allianz = 'Alliance';
text_k.verlassenes_tal = 'Abandoned valley';
text_k.besetztes_tal = 'Occupied oasis';
text_k.freie_oase = 'Unoccupied oasis';
var text_x = {};
text_x.r1 = 'Lumber';
text_x.r2 = 'Clay';
text_x.r3 = 'Iron';
text_x.r4 = 'Crop';
m_c.az = {"n1": ` + strconv.Itoa(d.North) + `, "n1p7": ` + strconv.Itoa(d.FarNorth) + `, "n2": ` + strconv.Itoa(d.East) + `, "n2p7": ` + strconv.Itoa(d.FarEast) + `, "n3": ` + strconv.Itoa(d.South) + `, "n3p7": ` + strconv.Itoa(d.FarSouth) + `, "n4": ` + strconv.Itoa(d.West) + `, "n4p7": ` + strconv.Itoa(d.FarWest) + `};
m_c.ad = ` + string(tiles) + `;
m_c.z = {"x": ` + strconv.Itoa(d.X) + `, "y": ` + strconv.Itoa(d.Y) + `};
m_c.size = 7;
m_c.world_max = ` + strconv.Itoa(d.HalfAxis) + `;
var mdim = {"x": 7, "y": 7, "rad": 3};
var mmode = 0;
function init_local() { map_init(); }
`
}

// mapScriptTag emits mapScript inside a script element; templ does not
// expand components inside <script>, so the tag is written as a whole.
func mapScriptTag(d karteResponse) templ.Component {
	return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		_, err := io.WriteString(w, "<script type=\"text/javascript\">"+mapScript(d)+"</script>")
		return err
	})
}

func itoa(i int) string { return strconv.Itoa(i) }
