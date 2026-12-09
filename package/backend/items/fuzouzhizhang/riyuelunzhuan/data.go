package riyuelunzhuan

import "maple/combat"

var data = combat.Gear{
	ID: "1467011", Name: "日月轮转", Set: "复奏之章", Slot: "earring",
	Levels:      map[int]combat.Stats{15: {HPBonus: 0.35}},
	ItemElement: "light", ItemElementBonus: .36,
	ItemAffixes: map[string][7]int{
		"猛击": {2, 2, 2, 3, 3, 3, 3},
		"累势": {0, 1, 1, 1, 1, 1, 1},
		"疾转": {0, 0, 1, 1, 3, 3, 3},
		"聚能": {0, 0, 0, 0, 0, 1, 1},
		"劲贯": {0, 0, 0, 0, 0, 0, 2},
	},
}
