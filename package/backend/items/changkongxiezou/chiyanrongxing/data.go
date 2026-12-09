package chiyanrongxing

import "maple/combat"

var data = combat.Gear{
	ID: "1460411", Name: "赤焰融星", Set: "长空协奏", Slot: "earring",
	Levels:      map[int]combat.Stats{15: {AttackBonus: .30}},
	ItemElement: "fire", ItemElementBonus: .36,
	ItemAffixes: map[string][7]int{
		"累势":    {2, 2, 4, 4, 6, 6, 6},
		"超限会心率": {0, 1, 1, 2, 2, 4, 4},
		"强袭·增伤": {0, 0, 0, 0, 0, 0, 2},
	},
}
