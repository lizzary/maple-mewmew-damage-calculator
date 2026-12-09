package chihenyujin

import "maple/combat"

var data = combat.Gear{
	ID: "1464811", Name: "赤痕余烬", Set: "隙间锐影", Slot: "ring",
	Levels:      map[int]combat.Stats{15: {EnergyRecharge: 0.3}},
	ItemElement: "fire", ItemElementBonus: .36,
	ItemAffixes: map[string][7]int{
		"猛击":    {2, 2, 3, 3, 3, 4, 4},
		"壁立":    {0, 1, 1, 3, 3, 3, 3},
		"星移·劲贯": {0, 0, 0, 0, 1, 1, 3},
	},
}
