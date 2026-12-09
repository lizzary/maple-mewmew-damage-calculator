package guilvzhishi

import "maple/combat"

var data = combat.Gear{
	ID: "1464911", Name: "归律之诗", Set: "陷阵勇志", Slot: "upper",
	Levels: map[int]combat.Stats{15: {HP: 3150}},
	ItemAffixes: map[string][7]int{
		"坚守": {2, 2, 2, 2, 2, 2, 2},
		"壁立": {0, 1, 1, 2, 2, 2, 2},
		"丰体": {0, 0, 2, 2, 2, 3, 5},
		"累势": {0, 0, 0, 0, 2, 2, 2},
	},
}
