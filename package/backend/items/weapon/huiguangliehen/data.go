package huiguangliehen

import "maple/combat"

var data = combat.Gear{
	ID: "1469111", Name: "辉光裂痕", Slot: "weapon",
	Levels:      map[int]combat.Stats{15: {EnergyRecharge: 0.3}},
	ItemElement: "light", ItemElementBonus: .36,
	ItemAffixes: map[string][7]int{
		"累势":    {2, 2, 3, 3, 3, 3, 3},
		"猛击":    {0, 1, 1, 1, 3, 3, 3},
		"聚能":    {0, 0, 0, 1, 1, 1, 3},
		"超限会心率": {0, 0, 0, 0, 0, 2, 2},
	},
}
