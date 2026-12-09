package xinghehuilan

import "maple/combat"

var data = combat.Gear{
	ID: "1467211", Name: "星河回澜", Set: "复奏之章", Slot: "ring",
	Levels:      map[int]combat.Stats{15: {EnergyRecharge: 0.3}},
	ItemElement: "light", ItemElementBonus: .36,
	ItemAffixes: map[string][7]int{
		"生息": {2, 2, 3, 3, 3, 3, 3},
		"猛击": {0, 1, 1, 3, 3, 4, 4},
		"劲贯": {0, 0, 0, 0, 2, 2, 4},
	},
}
