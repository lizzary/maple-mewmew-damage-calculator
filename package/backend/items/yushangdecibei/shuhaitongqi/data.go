package shuhaitongqi

import "maple/combat"

var data = combat.Gear{
	ID: "1466211", Name: "树海同契", Set: "愈伤的慈悲", Slot: "earring",
	Levels:      map[int]combat.Stats{15: {HealingBonus: 0.4}},
	ItemElement: "wood", ItemElementBonus: .36,
	ItemAffixes: map[string][7]int{
		"壁立": {2, 2, 2, 2, 2, 2, 2},
		"丰体": {0, 1, 1, 1, 1, 3, 3},
		"累势": {0, 0, 1, 1, 2, 2, 2},
		"疾转": {0, 0, 0, 1, 1, 1, 1},
		"雄发": {0, 0, 0, 0, 0, 0, 2},
	},
}
