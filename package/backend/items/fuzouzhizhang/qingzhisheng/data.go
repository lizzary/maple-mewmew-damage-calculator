package qingzhisheng

import "maple/combat"

var data = combat.Gear{
	ID: "1467111", Name: "青之生", Set: "复奏之章", Slot: "ring",
	Levels:      map[int]combat.Stats{15: {EnergyRecharge: 0.3}},
	ItemElement: "wood", ItemElementBonus: .36,
	ItemAffixes: map[string][7]int{
		"丰体": {2, 2, 2, 2, 2, 4, 4},
		"壁立": {0, 1, 1, 2, 4, 4, 4},
		"聚能": {0, 0, 1, 1, 1, 1, 2},
	},
}
