package yongzhederuiyi

import "maple/combat"

var data = combat.Gear{
	ID: "1461711", Name: "勇者的锐意", Set: "藏锋破势", Slot: "upper",
	Levels: map[int]combat.Stats{15: {HP: 3150}},
	ItemAffixes: map[string][7]int{
		"坚守": {2, 2, 2, 2, 2, 2, 2},
		"猛击": {0, 1, 1, 2, 2, 3, 3},
		"锐守": {0, 0, 1, 1, 2, 2, 3},
	},
}
