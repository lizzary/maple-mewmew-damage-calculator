package yongquanzhili

import "maple/combat"

var data = combat.Gear{
	ID: "1466111", Name: "涌泉之礼", Set: "愈伤的慈悲", Slot: "earring",
	Levels:      map[int]combat.Stats{15: {HealingBonus: 0.4}},
	ItemElement: "water", ItemElementBonus: .36,
	ItemAffixes: map[string][7]int{
		"丰体": {2, 2, 3, 3, 5, 5, 5},
		"壁立": {0, 1, 1, 1, 1, 1, 1},
		"聚能": {0, 0, 0, 1, 1, 3, 3},
		"坚守": {0, 0, 0, 0, 0, 0, 3},
	},
}
