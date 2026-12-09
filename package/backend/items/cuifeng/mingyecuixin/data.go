package mingyecuixin

import "maple/combat"

var data = combat.Gear{
	ID: "1464011", Name: "冥夜摧心", Set: "摧锋", Slot: "ring",
	Levels:      map[int]combat.Stats{15: {AttackBonus: 0.3}},
	ItemElement: "dark", ItemElementBonus: .36,
	ItemAffixes: map[string][7]int{
		"猛击":    {2, 2, 2, 2, 2, 4, 4},
		"强袭·增伤": {0, 1, 1, 2, 4, 4, 4},
		"贯击·增伤": {0, 0, 1, 1, 1, 1, 2},
	},
}
