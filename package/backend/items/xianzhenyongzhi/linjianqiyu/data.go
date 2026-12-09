package linjianqiyu

import "maple/combat"

var data = combat.Gear{
	ID: "1465811", Name: "林间祈语", Set: "陷阵勇志", Slot: "ring",
	Levels:      map[int]combat.Stats{15: {EnergyRecharge: 0.3}},
	ItemElement: "wind", ItemElementBonus: .36,
	ItemAffixes: map[string][7]int{
		"坚守": {2, 2, 2, 3, 3, 3, 3},
		"累势": {0, 1, 1, 1, 3, 3, 3},
		"聚能": {0, 0, 1, 1, 1, 2, 4},
	},
}
