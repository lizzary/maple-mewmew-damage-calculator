package sanyuezhihua

import "maple/combat"

var data = combat.Gear{
	ID: "1462311", Name: "散月之华", Set: "藏锋破势", Slot: "ring",
	Levels:      map[int]combat.Stats{15: {CritDamage: .29}},
	ItemElement: "dark", ItemElementBonus: .36,
	ItemAffixes: map[string][7]int{
		"坚守":    {2, 2, 2, 2, 2, 2, 2},
		"劲贯":    {0, 1, 1, 2, 2, 4, 6},
		"猛击":    {0, 0, 1, 1, 1, 1, 1},
		"劲贯·累势": {0, 0, 0, 0, 1, 1, 1},
	},
}
