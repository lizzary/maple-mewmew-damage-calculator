package qingxiaojueyi

import "maple/combat"

var data = combat.Gear{
	ID: "1464111", Name: "青霄决意", Set: "隙间锐影", Slot: "upper",
	Levels: map[int]combat.Stats{15: {HP: 3150}},
	ItemAffixes: map[string][7]int{
		"生息": {2, 2, 2, 3, 3, 3, 3},
		"累势": {0, 1, 1, 1, 1, 2, 3},
		"劲贯": {0, 0, 1, 1, 3, 3, 3},
	},
}
