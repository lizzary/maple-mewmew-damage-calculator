package cuihuaxiang

import "maple/combat"

var data = combat.Gear{
	ID: "1460511", Name: "翠华响", Set: "长空协奏", Slot: "earring",
	Levels:      map[int]combat.Stats{15: {AttackBonus: .30}},
	ItemElement: "wind", ItemElementBonus: .36,
	ItemAffixes: map[string][7]int{
		"累势":    {2, 2, 2, 2, 2, 2, 2},
		"超限会心率": {0, 1, 1, 2, 2, 3, 3},
		"贯击·增伤": {0, 0, 1, 1, 1, 1, 2},
		"超限·重锋": {0, 0, 0, 0, 1, 1, 1},
	},
}
