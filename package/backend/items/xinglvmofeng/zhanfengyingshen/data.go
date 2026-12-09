package zhanfengyingshen

import "maple/combat"

var data = combat.Gear{
	ID: "1467311", Name: "战风盈身", Set: "行旅磨锋", Slot: "upper",
	Levels: map[int]combat.Stats{15: {HP: 3150}},
	ItemAffixes: map[string][7]int{
		"丰体": {2, 2, 2, 2, 2, 2, 2},
		"壁立": {0, 1, 1, 2, 2, 3, 3},
		"雄发": {0, 0, 1, 1, 2, 2, 3},
	},
}
