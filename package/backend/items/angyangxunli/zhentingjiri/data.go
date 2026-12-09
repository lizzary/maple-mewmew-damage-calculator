package zhentingjiri

import "maple/combat"

var data = combat.Gear{
	ID: "1463211", Name: "震霆击日", Set: "昂扬巡礼", Slot: "ring",
	Levels:      map[int]combat.Stats{15: {EnergyRecharge: .30}},
	ItemElement: "thunder", ItemElementBonus: .36,
	ItemAffixes: map[string][7]int{
		"生息":   {2, 2, 2, 2, 2, 2, 2},
		"劲贯伤害": {0, 1, 1, 2, 2, 3, 5},
		"绝地":   {0, 0, 1, 1, 3, 3, 3},
	},
}
