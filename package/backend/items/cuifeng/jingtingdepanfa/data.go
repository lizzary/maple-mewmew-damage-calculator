package jingtingdepanfa

import "maple/combat"

var data = combat.Gear{
	ID: "1463911", Name: "惊霆的判罚", Set: "摧锋", Slot: "ring",
	Levels:      map[int]combat.Stats{15: {AttackBonus: 0.3}},
	ItemElement: "thunder", ItemElementBonus: .36,
	ItemAffixes: map[string][7]int{
		"猛击": {2, 2, 2, 2, 2, 4, 4},
		"累势": {0, 1, 1, 2, 2, 2, 2},
		"雄发": {0, 0, 1, 1, 3, 3, 5},
	},
}
