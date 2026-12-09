package mingyesuihun

import "maple/combat"

var data = combat.Gear{
	ID: "1463611", Name: "冥夜碎魂", Set: "摧锋", Slot: "earring",
	Levels:      map[int]combat.Stats{15: {BreakPower: 180}},
	ItemElement: "dark", ItemElementBonus: .36,
	ItemAffixes: map[string][7]int{
		"猛击": {2, 2, 2, 2, 2, 2, 2},
		"雄发": {0, 1, 1, 2, 4, 4, 5},
		"劲贯": {0, 0, 1, 1, 1, 2, 2},
	},
}
