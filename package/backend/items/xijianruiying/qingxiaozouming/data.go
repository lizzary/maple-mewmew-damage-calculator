package qingxiaozouming

import "maple/combat"

var data = combat.Gear{
	ID: "1464211", Name: "青霄奏鸣", Set: "隙间锐影", Slot: "lower",
	Levels: map[int]combat.Stats{15: {Defense: 148}},
	ItemAffixes: map[string][7]int{
		"丰体": {2, 2, 2, 3, 3, 3, 3},
		"生息": {0, 1, 1, 1, 3, 3, 3},
		"劲贯": {0, 0, 1, 1, 1, 2, 3},
	},
}
