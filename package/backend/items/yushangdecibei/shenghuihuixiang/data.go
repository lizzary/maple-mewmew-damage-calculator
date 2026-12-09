package shenghuihuixiang

import "maple/combat"

var data = combat.Gear{
	ID: "1466311", Name: "圣辉回响", Set: "愈伤的慈悲", Slot: "earring",
	Levels:      map[int]combat.Stats{15: {HealingBonus: 0.4}},
	ItemElement: "light", ItemElementBonus: .36,
	ItemAffixes: map[string][7]int{
		"生息": {2, 2, 2, 2, 4, 4, 4},
		"丰体": {0, 1, 1, 2, 2, 2, 2},
		"壁立": {0, 0, 1, 1, 1, 3, 5},
	},
}
