package support

import "testing"

type testVillage map[BuildingType]int

func (v testVillage) TypeLevel(t BuildingType) int { return v[t] }
func (v testVillage) HasType(t BuildingType) bool  { _, ok := v[t]; return ok }

func TestConstructible(t *testing.T) {
	tests := []struct {
		name     string
		building BuildingType
		village  testVillage
		tribe    Tribe
		capital  bool
		ok       bool
		missing  int
	}{
		{"main building in an empty village", MainBuilding, testVillage{}, Roman, true, true, 0},
		{"second main building", MainBuilding, testVillage{MainBuilding: 1}, Roman, true, false, 1},
		{"barracks needs main building 3 and rally point", Barracks, testVillage{MainBuilding: 1}, Roman, true, false, 2},
		{"barracks with its needs", Barracks, testVillage{MainBuilding: 3, RallyPoint: 1}, Roman, true, true, 0},
		{"second cranny before max level", Cranny, testVillage{Cranny: 5}, Roman, true, false, 1},
		{"second cranny at max level", Cranny, testVillage{Cranny: 10}, Roman, true, true, 0},
		{"palace next to a residence", Palace, testVillage{MainBuilding: 5, Embassy: 1, Residence: 1}, Roman, true, false, 1},
		{"brewery for a roman", Brewery, testVillage{RallyPoint: 10, Granary: 20}, Roman, true, false, 1},
		{"great barracks in the capital", GreatBarracks, testVillage{Barracks: 20}, Roman, true, false, 1},
		{"great warehouse needs an artifact", GreatWarehouse, testVillage{MainBuilding: 10}, Roman, true, false, 1},
		{"a resource field is not a town building", Woodcutter, testVillage{}, Roman, true, false, 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			missing, ok := Constructible(tt.building, tt.village, tt.tribe, tt.capital)
			if ok != tt.ok || len(missing) != tt.missing {
				t.Errorf("Constructible = %v, %v; want ok %v with %d missing", missing, ok, tt.ok, tt.missing)
			}
		})
	}
}
