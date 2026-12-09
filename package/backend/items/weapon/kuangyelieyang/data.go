package kuangyelieyang

import "maple/combat"

var data = combat.Gear{
	ID: "1468111", Name: "旷野烈阳", Slot: "weapon",
	Levels:      map[int]combat.Stats{15: {AttackBonus: 0.3}},
	ItemElement: "fire", ItemElementBonus: .36,
	ItemAffixes: map[string][7]int{
		"猛击":    {2, 2, 3, 3, 3, 4, 4},
		"贯击·增伤": {0, 1, 1, 2, 2, 2, 4},
		"劲贯":    {0, 0, 0, 0, 2, 2, 2},
	},
}
