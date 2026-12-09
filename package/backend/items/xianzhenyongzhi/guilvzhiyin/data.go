package guilvzhiyin

import "maple/combat"

var data = combat.Gear{
	ID: "1465011", Name: "归律之音", Set: "陷阵勇志", Slot: "lower",
	Levels: map[int]combat.Stats{15: {Defense: 148}},
	ItemAffixes: map[string][7]int{
		"坚守": {2, 2, 2, 2, 2, 2, 2},
		"累势": {0, 1, 1, 1, 1, 1, 1},
		"猛击": {0, 0, 1, 1, 3, 3, 3},
		"壁立": {0, 0, 0, 1, 1, 1, 3},
		"丰体": {0, 0, 0, 0, 0, 2, 2},
	},
}
