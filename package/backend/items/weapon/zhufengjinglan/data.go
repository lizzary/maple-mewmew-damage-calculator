package zhufengjinglan

import "maple/combat"

var data = combat.Gear{
	ID: "1372411", Name: "逐风惊岚", Rarity: "紫色", Slot: "weapon", MaxStars: 3,
	Levels: map[int]combat.Stats{12: {AttackFlat: 268, OverlimitCritRate: 0.067}},
	ItemAffixes: map[string][7]int{
		"累势":   {0, 1, 1, 2},
		"超限强度": {0, 0, 1, 1},
	},
}
