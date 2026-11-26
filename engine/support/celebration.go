package support

import "math"

// CelebrationType is a Town Hall celebration: small or great.
type CelebrationType string

const (
	SmallCelebration CelebrationType = "small"
	GreatCelebration CelebrationType = "great"
)

// Celebration is what a celebration costs and earns, from cel.php.
type Celebration struct {
	Cost          Resources
	CulturePoints int64
	MinTownHall   int // Town Hall level needed
}

var celebrations = map[CelebrationType]Celebration{
	SmallCelebration: {Cost: Resources{6400, 6650, 5940, 1340}, CulturePoints: 500, MinTownHall: 1},
	GreatCelebration: {Cost: Resources{29700, 33250, 32000, 6700}, CulturePoints: 2000, MinTownHall: 10},
}

// CelebrationOf returns a celebration's data.
func CelebrationOf(t CelebrationType) (Celebration, bool) {
	c, ok := celebrations[t]
	return c, ok
}

// smallCelebrationSeconds is how long a small celebration lasts per Town
// Hall level 1-20 (cel.php $sc); greatCelebrationSeconds per level 10-20
// ($gc).
var (
	smallCelebrationSeconds = []int{86400, 83290, 80291, 77401, 74614, 71928, 69338, 66843, 64436, 62117, 59880, 57725, 55647, 53643, 51712, 49850, 48056, 46326, 44658, 43050}
	greatCelebrationSeconds = []int{155291, 149701, 144312, 139116, 134108, 129280, 124626, 120140, 115815, 111645, 107626}
)

// CelebrationDuration is how many game seconds a celebration lasts at a
// Town Hall level, 0 when the level does not allow it.
func CelebrationDuration(t CelebrationType, townHallLevel int) int {
	switch t {
	case SmallCelebration:
		if townHallLevel < 1 {
			return 0
		}
		return smallCelebrationSeconds[int(math.Min(float64(townHallLevel), 20))-1]
	case GreatCelebration:
		if townHallLevel < 10 {
			return 0
		}
		return greatCelebrationSeconds[int(math.Min(float64(townHallLevel), 20))-10]
	}
	return 0
}
