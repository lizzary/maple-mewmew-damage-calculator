package yingyongshouwang

import "maple/combat"

var data = combat.Gear{
	ID: "1469511", Name: "英勇守望", Set: "陷阵勇志", Slot: "ring",
	Levels:      map[int]combat.Stats{15: {EnergyRecharge: 0.3}},
	ItemElement: "none", ItemElementBonus: .36,
	ItemAffixes: map[string][7]int{
		"坚守": {2, 2, 2, 2, 2, 2, 2},
		"猛击": {0, 1, 1, 2, 2, 2, 2},
		"聚能": {0, 0, 1, 1, 1, 1, 3},
		"累势": {0, 0, 0, 0, 2, 4, 4},
	},
}
