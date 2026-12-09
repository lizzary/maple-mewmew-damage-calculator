package qilvzhilv

import "maple/combat"

var data = combat.Gear{
	ID: "1461011", Name: "齐律之履", Set: "星月齐音", Slot: "lower",
	Levels: map[int]combat.Stats{15: {Defense: 148}},
	ItemAffixes: map[string][7]int{
		"超限会心率": {2, 2, 2, 3, 3, 4, 4},
		"凶蚀":    {0, 1, 1, 1, 3, 3, 3},
		"疾转":    {0, 0, 1, 1, 1, 1, 2},
	},
}
