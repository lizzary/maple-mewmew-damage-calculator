package shentingzhenyan

import "maple/combat"

var data = combat.Gear{
	ID: "1372511", Name: "深庭箴言", Rarity: "紫色", Slot: "weapon", MaxStars: 3,
	Levels: map[int]combat.Stats{12: {AttackFlat: 268, EnergyRecharge: 0.201}},
	ItemAffixes: map[string][7]int{
		"聚能": {0, 1, 1, 2},
		"生息": {0, 0, 1, 1},
	},
}
