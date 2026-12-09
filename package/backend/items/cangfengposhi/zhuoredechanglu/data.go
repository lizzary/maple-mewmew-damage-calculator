package zhuoredechanglu

import "maple/combat"

var data = combat.Gear{
	ID: "1462411", Name: "灼热的长路", Set: "藏锋破势", Slot: "ring",
	Levels:      map[int]combat.Stats{15: {CritDamage: .29}},
	ItemElement: "fire", ItemElementBonus: .36,
	ItemAffixes: map[string][7]int{
		"丰体":    {2, 2, 2, 2, 2, 2, 2},
		"劲贯":    {0, 2, 2, 3, 3, 4, 6},
		"贯击·增伤": {0, 0, 2, 2, 4, 4, 4},
	},
}
