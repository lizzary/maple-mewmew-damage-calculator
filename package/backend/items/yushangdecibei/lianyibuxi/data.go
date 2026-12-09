package lianyibuxi

import "maple/combat"

var data = combat.Gear{
	ID: "1466411", Name: "涟漪不息", Set: "愈伤的慈悲", Slot: "ring",
	Levels:      map[int]combat.Stats{15: {CooldownReduction: 0.1}},
	ItemElement: "water", ItemElementBonus: .36,
	ItemAffixes: map[string][7]int{
		"累势": {2, 2, 2, 2, 2, 2, 2},
		"生息": {0, 1, 1, 2, 2, 3, 3},
		"疾转": {0, 0, 1, 1, 3, 3, 3},
		"雄发": {0, 0, 0, 0, 0, 0, 2},
	},
}
