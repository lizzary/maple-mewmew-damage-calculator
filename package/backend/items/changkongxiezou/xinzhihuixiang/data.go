package xinzhihuixiang

import "maple/combat"

var data = combat.Gear{
	ID: "1460211", Name: "心之回响", Set: "长空协奏", Slot: "lower",
	Levels: map[int]combat.Stats{15: {Defense: 148}},
	ItemAffixes: map[string][7]int{
		"生息":    {2, 2, 2, 3, 3, 3, 3},
		"超限会心率": {0, 1, 2, 2, 2, 3, 3},
		"强袭·增伤": {0, 0, 0, 0, 2, 2, 4},
	},
}
