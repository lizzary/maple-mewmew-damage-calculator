package youyueyin

import "maple/combat"

var data = combat.Gear{
	ID: "1464411", Name: "幽月印", Set: "隙间锐影", Slot: "earring",
	Levels:      map[int]combat.Stats{15: {BreakPower: 180}},
	ItemElement: "earth", ItemElementBonus: .36,
	ItemAffixes: map[string][7]int{
		"猛击": {2, 2, 2, 2, 2, 2, 2},
		"丰体": {0, 1, 3, 3, 4, 5, 5},
		"劲贯": {0, 0, 0, 1, 1, 1, 2},
	},
}
