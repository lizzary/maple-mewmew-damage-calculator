package rantiezhixiang

import "maple/combat"

var data = combat.Gear{
	ID: "1372211", Name: "燃铁之响", Rarity: "紫色", Slot: "weapon", MaxStars: 3,
	Levels: map[int]combat.Stats{12: {AttackFlat: 268, CritDamage: 0.1944}},
	ItemAffixes: map[string][7]int{
		"劲贯":    {0, 1, 1, 2},
		"贯击·增伤": {0, 0, 1, 1},
	},
}
