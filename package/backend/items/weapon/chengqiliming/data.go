package chengqiliming

import "maple/combat"

var data = combat.Gear{
	ID: "1372111", Name: "承启黎明", Rarity: "紫色", Slot: "weapon", MaxStars: 3,
	Levels: map[int]combat.Stats{12: {AttackFlat: 268, CritRate: 0.107}},
	ItemAffixes: map[string][7]int{
		"劲贯": {0, 1, 1, 2},
		"锐守": {0, 0, 1, 1},
	},
}
