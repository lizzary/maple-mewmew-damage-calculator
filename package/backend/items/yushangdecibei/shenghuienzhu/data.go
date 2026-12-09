package shenghuienzhu

import "maple/combat"

var data = combat.Gear{
	ID: "1466611", Name: "圣辉恩祝", Set: "愈伤的慈悲", Slot: "ring",
	Levels:      map[int]combat.Stats{15: {CooldownReduction: 0.1}},
	ItemElement: "light", ItemElementBonus: .36,
	ItemAffixes: map[string][7]int{
		"丰体": {2, 2, 3, 3, 3, 5, 5},
		"生息": {0, 1, 1, 3, 3, 3, 3},
		"雄发": {0, 0, 0, 0, 2, 2, 4},
	},
}
