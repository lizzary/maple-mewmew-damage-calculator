package chengfengchangxing

import "maple/combat"

var data = combat.Gear{
	ID: "1463811", Name: "乘风长行", Set: "摧锋", Slot: "ring",
	Levels:      map[int]combat.Stats{15: {AttackBonus: 0.3}},
	ItemElement: "wind", ItemElementBonus: .36,
	ItemAffixes: map[string][7]int{
		"猛击":    {2, 3, 3, 4, 4, 4, 4},
		"贯击·增伤": {0, 0, 1, 1, 2, 3, 4},
	},
}
