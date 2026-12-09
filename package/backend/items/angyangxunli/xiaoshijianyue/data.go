package xiaoshijianyue

import "maple/combat"

var data = combat.Gear{
	ID: "1463111", Name: "宵时见月", Set: "昂扬巡礼", Slot: "ring",
	Levels:      map[int]combat.Stats{15: {EnergyRecharge: .30}},
	ItemElement: "dark", ItemElementBonus: .36,
	ItemAffixes: map[string][7]int{
		"猛击":    {2, 2, 2, 2, 2, 2, 2},
		"劲贯":    {0, 1, 1, 2, 2, 2, 2},
		"贯击·增伤": {0, 0, 1, 1, 2, 2, 3},
		"殊死":    {0, 0, 0, 0, 0, 1, 1},
	},
}
