package qingtenglizan

import "maple/combat"

var data = combat.Gear{
	ID: "1466511", Name: "青藤礼赞", Set: "愈伤的慈悲", Slot: "ring",
	Levels:      map[int]combat.Stats{15: {CooldownReduction: 0.1}},
	ItemElement: "wood", ItemElementBonus: .36,
	ItemAffixes: map[string][7]int{
		"生息": {2, 2, 2, 2, 2, 4, 4},
		"累势": {0, 1, 1, 1, 3, 3, 3},
		"壁立": {0, 0, 1, 3, 3, 3, 3},
		"疾转": {0, 0, 0, 0, 0, 0, 2},
	},
}
