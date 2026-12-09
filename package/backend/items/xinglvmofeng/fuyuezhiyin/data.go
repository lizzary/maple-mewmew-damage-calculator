package fuyuezhiyin

import "maple/combat"

var data = combat.Gear{
	ID: "1467611", Name: "负岳之印", Set: "行旅磨锋", Slot: "earring",
	Levels:      map[int]combat.Stats{15: {DefenseBonus: .37}},
	ItemElement: "earth", ItemElementBonus: .36,
	ItemAffixes: map[string][7]int{
		"累势": {2, 2, 3, 3, 3, 3, 3},
		"猛击": {0, 2, 2, 2, 2, 2, 4},
		"疾转": {0, 0, 0, 1, 1, 3, 3},
		"聚能": {0, 0, 0, 0, 2, 2, 2},
	},
}
