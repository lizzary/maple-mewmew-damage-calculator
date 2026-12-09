package anhualiaoluan

import "maple/combat"

var data = combat.Gear{
	ID: "1468011", Name: "暗华缭乱", Slot: "weapon",
	Levels:      map[int]combat.Stats{15: {AttackBonus: 0.3}},
	ItemElement: "dark", ItemElementBonus: .36,
	ItemAffixes: map[string][7]int{
		"猛击":    {2, 2, 3, 3, 3, 3, 3},
		"锐守":    {0, 1, 1, 2, 2, 3, 3},
		"劲贯":    {0, 0, 0, 0, 2, 2, 2},
		"劲贯·累势": {0, 0, 0, 0, 0, 0, 1},
	},
}
