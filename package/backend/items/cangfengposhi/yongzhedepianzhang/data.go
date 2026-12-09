package yongzhedepianzhang

import "maple/combat"

var data = combat.Gear{
	ID: "1461811", Name: "勇者的篇章", Set: "藏锋破势", Slot: "lower",
	Levels: map[int]combat.Stats{15: {Defense: 148}},
	ItemAffixes: map[string][7]int{
		"丰体": {2, 2, 2, 2, 2, 2, 2},
		"猛击": {0, 1, 1, 2, 2, 3, 3},
		"锐守": {0, 0, 1, 1, 2, 2, 3},
	},
}
