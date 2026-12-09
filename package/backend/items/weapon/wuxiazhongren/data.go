package wuxiazhongren

import "maple/combat"

var data = combat.Gear{
	ID: "1469311", Name: "无瑕重刃", Slot: "weapon",
	Levels:      map[int]combat.Stats{15: {EnergyRecharge: 0.3}},
	ItemElement: "none", ItemElementBonus: .36,
	ItemAffixes: map[string][7]int{
		"猛击":    {2, 2, 3, 3, 3, 6, 6},
		"疾转":    {0, 1, 1, 1, 1, 1, 1},
		"坚守":    {0, 0, 0, 2, 2, 2, 2},
		"超限强度":  {0, 0, 0, 0, 3, 3, 3},
		"强袭·增伤": {0, 0, 0, 0, 0, 0, 1},
	},
}
