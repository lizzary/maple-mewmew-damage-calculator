package julangjitian

import "maple/combat"

var data = combat.Gear{
	ID: "1467711", Name: "巨浪击天", Set: "行旅磨锋", Slot: "ring",
	Levels:      map[int]combat.Stats{15: {EnergyRecharge: .30}},
	ItemElement: "water", ItemElementBonus: .36,
	ItemAffixes: map[string][7]int{
		"生息": {2, 3, 3, 5, 5, 7, 7},
		"丰体": {0, 0, 2, 2, 2, 2, 2},
		"猛击": {0, 0, 0, 0, 2, 2, 4},
	},
}
