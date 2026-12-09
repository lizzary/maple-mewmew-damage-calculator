package shenzangzhiyuan

import "maple/combat"

var data = combat.Gear{
	ID: "1464311", Name: "深葬之渊", Set: "隙间锐影", Slot: "earring",
	Levels:      map[int]combat.Stats{15: {BreakPower: 180}},
	ItemElement: "water", ItemElementBonus: .36,
	ItemAffixes: map[string][7]int{
		"猛击": {2, 2, 2, 2, 2, 2, 2},
		"累势": {0, 1, 1, 2, 3, 3, 4},
		"劲贯": {0, 0, 1, 1, 1, 2, 2},
	},
}
