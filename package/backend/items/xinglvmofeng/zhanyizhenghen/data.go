package zhanyizhenghen

import "maple/combat"

var data = combat.Gear{
	ID: "1467411", Name: "战意征痕", Set: "行旅磨锋", Slot: "lower",
	Levels: map[int]combat.Stats{15: {Defense: 148}},
	ItemAffixes: map[string][7]int{
		"累势": {2, 2, 2, 2, 2, 3, 3},
		"丰体": {0, 1, 1, 1, 1, 1, 1},
		"猛击": {0, 0, 1, 2, 2, 2, 2},
		"雄发": {0, 0, 0, 0, 1, 1, 3},
	},
}
