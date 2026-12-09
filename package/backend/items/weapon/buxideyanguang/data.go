package buxideyanguang

import "maple/combat"

var data = combat.Gear{
	ID: "1468711", Name: "不熄的炎光", Slot: "weapon",
	Levels:      map[int]combat.Stats{15: {EnergyRecharge: 0.3}},
	ItemElement: "fire", ItemElementBonus: .36,
	ItemAffixes: map[string][7]int{
		"猛击":    {2, 2, 3, 3, 3, 6, 6},
		"疾转":    {0, 1, 1, 1, 1, 1, 1},
		"坚守":    {0, 0, 0, 2, 2, 2, 2},
		"超限强度":  {0, 0, 0, 0, 3, 3, 3},
		"强袭·增伤": {0, 0, 0, 0, 0, 0, 1},
	},
}
