package pantuyihen

import "maple/combat"

var data = combat.Gear{
	ID: "1467811", Name: "磐途遗痕", Set: "行旅磨锋", Slot: "ring",
	Levels:      map[int]combat.Stats{15: {EnergyRecharge: .30}},
	ItemElement: "earth", ItemElementBonus: .36,
	ItemAffixes: map[string][7]int{
		"生息": {2, 2, 3, 3, 3, 3, 3},
		"壁立": {0, 1, 1, 3, 3, 3, 3},
		"聚能": {0, 0, 0, 0, 2, 2, 4},
		"丰体": {0, 0, 0, 0, 0, 3, 3},
	},
}
