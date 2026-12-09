package chengfengxunkong

import "maple/combat"

var data = combat.Gear{
	ID: "1463511", Name: "乘风巡空", Set: "摧锋", Slot: "earring",
	Levels:      map[int]combat.Stats{15: {BreakPower: 180}},
	ItemElement: "wind", ItemElementBonus: .36,
	ItemAffixes: map[string][7]int{
		"猛击":    {2, 2, 2, 2, 2, 2, 2},
		"累势":    {0, 1, 1, 1, 1, 1, 3},
		"劲贯":    {0, 0, 1, 1, 2, 2, 2},
		"贯击·增伤": {0, 0, 0, 1, 1, 2, 2},
	},
}
