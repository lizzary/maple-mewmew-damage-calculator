package pofengzhifeng

import "maple/combat"

var data = combat.Gear{
	ID: "1463411", Name: "破风之锋", Set: "摧锋", Slot: "lower",
	Levels: map[int]combat.Stats{15: {Defense: 148}},
	ItemAffixes: map[string][7]int{
		"丰体": {2, 2, 2, 2, 2, 4, 4},
		"生息": {0, 1, 1, 2, 2, 2, 2},
		"劲贯": {0, 0, 1, 1, 2, 2, 3},
	},
}
