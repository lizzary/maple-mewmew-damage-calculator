package xunxingzhifeng

import "maple/combat"

var data = combat.Gear{
	ID: "1460911", Name: "巡星之风", Set: "星月齐音", Slot: "upper",
	Levels: map[int]combat.Stats{15: {HP: 3150}},
	ItemAffixes: map[string][7]int{
		"坚守":   {2, 2, 2, 3, 3, 4, 4},
		"超限强度": {0, 1, 1, 1, 1, 1, 3},
		"累势":   {0, 0, 1, 1, 3, 3, 3},
	},
}
