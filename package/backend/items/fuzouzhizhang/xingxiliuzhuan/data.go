package xingxiliuzhuan

import "maple/combat"

var data = combat.Gear{
	ID: "1466711", Name: "星息流转", Set: "复奏之章", Slot: "upper",
	Levels: map[int]combat.Stats{15: {HP: 3150}},
	ItemAffixes: map[string][7]int{
		"累势": {2, 3, 3, 3, 3, 3, 3},
		"疾转": {0, 0, 1, 1, 3, 3, 3},
		"聚能": {0, 0, 0, 1, 1, 1, 3},
		"坚守": {0, 0, 0, 0, 0, 3, 3},
	},
}
