package gumuzhiyu

import "maple/combat"

var data = combat.Gear{
	ID: "1469011", Name: "古木之谕", Slot: "weapon",
	Levels:      map[int]combat.Stats{15: {EnergyRecharge: 0.3}},
	ItemElement: "wood", ItemElementBonus: .36,
	ItemAffixes: map[string][7]int{
		"丰体": {2, 3, 3, 4, 4, 4, 4},
		"生息": {0, 0, 1, 1, 1, 3, 3},
		"疾转": {0, 0, 0, 0, 1, 1, 3},
	},
}
