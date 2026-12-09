package hongliuzhinu

import "maple/combat"

var data = combat.Gear{
	ID: "1372611", Name: "洪流之怒", Rarity: "紫色", Slot: "weapon", MaxStars: 3,
	Levels: map[int]combat.Stats{12: {AttackFlat: 268, AttackBonus: 0.201}},
	ItemAffixes: map[string][7]int{
		"猛击": {0, 1, 1, 2},
		"累势": {0, 0, 1, 1},
	},
}
