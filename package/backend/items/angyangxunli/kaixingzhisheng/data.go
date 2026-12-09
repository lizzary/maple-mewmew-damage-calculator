package kaixingzhisheng

import "maple/combat"

var data = combat.Gear{
	ID: "1462611", Name: "凯行之声", Set: "昂扬巡礼", Slot: "lower",
	Levels: map[int]combat.Stats{15: {Defense: 148}},
	ItemAffixes: map[string][7]int{
		"丰体": {2, 2, 3, 3, 3, 3, 3},
		"猛击": {0, 1, 1, 2, 2, 3, 3},
		"殊死": {0, 0, 0, 0, 2, 2, 3},
	},
}
