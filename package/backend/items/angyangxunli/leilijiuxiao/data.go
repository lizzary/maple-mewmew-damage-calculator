package leilijiuxiao

import "maple/combat"

var data = combat.Gear{
	ID: "1462911", Name: "雷唳九霄", Set: "昂扬巡礼", Slot: "earring",
	Levels:      map[int]combat.Stats{15: {CritDamage: .29}},
	ItemElement: "thunder", ItemElementBonus: .36,
	ItemAffixes: map[string][7]int{
		"坚守":   {2, 2, 2, 2, 2, 2, 2},
		"劲贯伤害": {0, 1, 1, 2, 4, 4, 5},
		"殊死":   {0, 0, 1, 1, 1, 2, 2},
	},
}
