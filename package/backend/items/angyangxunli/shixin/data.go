package shixin

import "maple/combat"

var data = combat.Gear{
	ID: "1462711", Name: "石心", Set: "昂扬巡礼", Slot: "earring",
	Levels:      map[int]combat.Stats{15: {CritDamage: .29}},
	ItemElement: "earth", ItemElementBonus: .36,
	ItemAffixes: map[string][7]int{
		"坚守":   {2, 2, 2, 2, 2, 3, 3},
		"劲贯伤害": {0, 1, 1, 2, 4, 4, 5},
		"殊死":   {0, 0, 1, 1, 1, 1, 1},
	},
}
