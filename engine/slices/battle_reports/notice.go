package battle_reports

// NoticeClass names the legacy report kinds (Templates/Notice/all.tpl),
// by the ntype the original stored with a report.
var NoticeClass = map[int]string{
	0: "Scout Report", 1: "Won as attacker without losses", 2: "Won as attacker with losses",
	3: "Lost as attacker with losses", 4: "Won as defender without losses", 5: "Won as defender with losses",
	6: "Lost as defender with losses", 7: "Lost as defender without losses", 8: "Reinforcement arrived",
	10: "Wood Delivered", 11: "Clay Delivered", 12: "Iron Delivered", 13: "Crop Delivered",
	18: "Won scouting as attacker", 19: "Lost scouting as attacker", 20: "Won scouting as defender",
	21: "Lost scouting as defender", 22: "Scout Report",
}

// NoticeType is the legacy kind (ntype) of the report as the player it is
// for sees it, which picks its icon and its category.
func (r Report) NoticeType() int {
	switch {
	case r.Scout && r.AttackerSide:
		if r.AttackerWon {
			return 18
		}
		return 19
	case r.Scout:
		if r.AttackerWon {
			return 21
		}
		return 20
	case r.AttackerSide && !r.AttackerWon:
		return 3
	case r.AttackerSide && lost(r.Attacker):
		return 2
	case r.AttackerSide:
		return 1
	case r.AttackerWon && lost(r.Defender):
		return 6
	case r.AttackerWon:
		return 7
	case lost(r.Defender):
		return 5
	}
	return 4
}

func lost(s Side) bool {
	for _, n := range s.Losses {
		if n > 0 {
			return true
		}
	}
	return false
}
