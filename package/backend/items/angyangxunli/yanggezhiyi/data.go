package yanggezhiyi

import "maple/combat"

var data = combat.Gear{
	ID: "1462511", Name: "扬戈之意", Set: "昂扬巡礼", Slot: "upper",
	Levels: map[int]combat.Stats{15: {HP: 3150}},
	ItemAffixes: map[string][7]int{
		"坚守": {2, 2, 3, 3, 3, 3, 3},
		"猛击": {0, 1, 1, 2, 2, 3, 3},
		"殊死": {0, 0, 0, 0, 2, 2, 3},
	},
}
