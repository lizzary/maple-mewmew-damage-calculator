package shuangxuewannian

import "maple/combat"

var data = combat.Gear{
	ID: "1468811", Name: "霜雪万年", Slot: "weapon",
	Levels:      map[int]combat.Stats{15: {Overlimit: 320}},
	ItemElement: "ice", ItemElementBonus: .36,
	ItemAffixes: map[string][7]int{
		"超限强度":  {2, 3, 3, 4, 4, 4, 4},
		"超限会心率": {0, 0, 1, 1, 1, 1, 3},
		"绝地":    {0, 0, 0, 0, 1, 2, 2},
	},
}
