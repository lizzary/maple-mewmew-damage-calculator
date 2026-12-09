package xuntingduanyue

import "maple/combat"

var data = combat.Gear{
	ID: "1468411", Name: "迅霆断岳", Slot: "weapon",
	Levels:      map[int]combat.Stats{15: {EnergyRecharge: 0.3}},
	ItemElement: "thunder", ItemElementBonus: .36,
	ItemAffixes: map[string][7]int{
		"猛击": {2, 2, 2, 2, 2, 2, 4},
		"累势": {0, 1, 1, 2, 2, 3, 3},
		"劲贯": {0, 0, 1, 1, 2, 2, 2},
	},
}
