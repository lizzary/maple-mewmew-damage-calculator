package liekongzhiji

import "maple/combat"

var data = combat.Gear{
	ID: "1372311", Name: "裂空之击", Rarity: "紫色", Slot: "weapon", MaxStars: 3,
	Levels: map[int]combat.Stats{12: {AttackFlat: 268, Overlimit: 210}},
	ItemAffixes: map[string][7]int{
		"超限强度": {0, 1, 1, 2},
		"累势":   {0, 0, 1, 1},
	},
}
