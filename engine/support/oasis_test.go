package support

import "testing"

func TestInitialOasisAnimalsAreDeterministicAndInRange(t *testing.T) {
	a := InitialOasisAnimals(1, 42, 1234)
	b := InitialOasisAnimals(1, 42, 1234)
	if len(a) == 0 || a[WildBoar] < 5 || a[WildBoar] > 14 {
		t.Fatalf("animals = %v", a)
	}
	for tt, n := range a {
		if b[tt] != n {
			t.Errorf("not deterministic: %v vs %v", a, b)
		}
		if !IsNature(tt) {
			t.Errorf("%v is not an animal", tt)
		}
	}
	if c := InitialOasisAnimals(1, 42, 1235); c[WildBoar] == a[WildBoar] && c[Wolf] == a[Wolf] && c[Bear] == a[Bear] {
		t.Logf("neighbouring tiles rolled the same (possible but unlikely): %v", c)
	}
	if InitialOasisAnimals(99, 1, 1) != nil && len(InitialOasisAnimals(99, 1, 1)) != 0 {
		t.Errorf("a village layout has no animals")
	}
}

func TestOasisAnimalsPerLayout(t *testing.T) {
	for layout := uint64(1); layout <= 12; layout++ {
		if len(OasisAnimalRanges(layout)) < 3 {
			t.Errorf("layout %d has %d animal types", layout, len(OasisAnimalRanges(layout)))
		}
	}
	// The +50% crop oasis holds the richest mix (:483-493).
	if r := OasisAnimalRanges(12); len(r) != 6 || r[0].Type != Rat || r[0].Min != 10 || r[0].Max != 24 {
		t.Errorf("layout 12 = %v", r)
	}
}

func TestRegrownAnimals(t *testing.T) {
	animals := Troops{WildBoar: 2}
	if got := RegrownAnimals(animals, 1, 0); got[WildBoar] != 2 || got[Wolf] != 0 {
		t.Errorf("no interval: %v", got)
	}
	// One period adds the average roll to every type at or below the cap.
	got := RegrownAnimals(animals, 1, 1)
	if got[WildBoar] != 2+9 || got[Wolf] != 2 || got[Bear] != 2 {
		t.Errorf("one interval: %v", got)
	}
	// Above the cap a type stops growing; the others go on.
	got = RegrownAnimals(Troops{WildBoar: 31, Wolf: 30}, 1, 1)
	if got[WildBoar] != 31 || got[Wolf] != 32 {
		t.Errorf("capped: %v", got)
	}
	// Many periods end once everything is above the cap.
	got = RegrownAnimals(nil, 1, 1000)
	if got[WildBoar] <= NatureCap || got[Wolf] <= NatureCap || got[WildBoar] > NatureCap+9 {
		t.Errorf("long regrowth: %v", got)
	}
	if animals[WildBoar] != 2 {
		t.Errorf("input changed: %v", animals)
	}
}

func TestRegrowthIntervals(t *testing.T) {
	if RegrowthIntervals(-5) != 0 || RegrowthIntervals(NatureRegrowthSeconds-1) != 0 || RegrowthIntervals(NatureRegrowthSeconds) != 1 || RegrowthIntervals(3*NatureRegrowthSeconds+7) != 3 {
		t.Errorf("intervals wrong")
	}
}

func TestOasisStock(t *testing.T) {
	full := Resources{OasisStartStock, OasisStartStock, OasisStartStock, OasisStartStock}
	if got := OasisStock(full, 3600, 1); got != full {
		t.Errorf("a full oasis stays full: %v", got)
	}
	// 40 per hour at speed 1, 400 per hour at speed 10.
	if got := OasisStock(Resources{0, 100, 800, 10}, 3600, 1); got != (Resources{40, 140, 800, 50}) {
		t.Errorf("one hour: %v", got)
	}
	if got := OasisStock(Resources{0, 0, 0, 0}, 1800, 10); got != (Resources{200, 200, 200, 200}) {
		t.Errorf("half an hour at 10x: %v", got)
	}
	if got := OasisStock(Resources{0, 0, 0, 0}, 36000, 1); got != (Resources{400, 400, 400, 400}) {
		t.Errorf("ten hours: %v", got)
	}
}

func TestOasisIDIsStable(t *testing.T) {
	w := [16]byte{1, 2, 3}
	if OasisID(w, 7) != OasisID(w, 7) || OasisID(w, 7) == OasisID(w, 8) {
		t.Errorf("oasis ids")
	}
}
