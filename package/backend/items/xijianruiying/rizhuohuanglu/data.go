package rizhuohuanglu

import "maple/combat"

var data = combat.Gear{
	ID: "1464511", Name: "日灼荒路", Set: "隙间锐影", Slot: "earring",
	Levels:      map[int]combat.Stats{15: {BreakPower: 180}},
	ItemElement: "fire", ItemElementBonus: .36,
	ItemAffixes: map[string][7]int{
		"猛击": {2, 2, 2, 2, 2, 2, 2},
		"丰体": {0, 1, 1, 2, 2, 3, 3},
		"劲贯": {0, 0, 1, 1, 2, 2, 3},
	},
}
