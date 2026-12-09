package xingyuntongsheng

import "maple/combat"

var data = combat.Gear{
	ID: "1460111", Name: "星云同声", Set: "长空协奏", Slot: "upper",
	Levels: map[int]combat.Stats{15: {HP: 3150}},
	ItemAffixes: map[string][7]int{
		"坚守":   {2, 2, 3, 4, 4, 6, 6},
		"超限强度": {0, 1, 1, 1, 3, 3, 4},
	},
}
