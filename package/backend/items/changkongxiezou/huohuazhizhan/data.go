package huohuazhizhan

import "maple/combat"

var data = combat.Gear{
	ID: "1460711", Name: "火华之绽", Set: "长空协奏", Slot: "ring",
	Levels:      map[int]combat.Stats{15: {Overlimit: 320}},
	ItemElement: "fire", ItemElementBonus: .36,
	ItemAffixes: map[string][7]int{
		"坚守":   {2, 2, 2, 2, 2, 2, 2},
		"生息":   {0, 1, 3, 3, 3, 3, 3},
		"绝地":   {0, 0, 0, 1, 1, 2, 4},
		"超限强度": {0, 0, 0, 0, 2, 2, 2},
	},
}
