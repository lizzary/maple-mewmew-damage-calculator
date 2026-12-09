package wuguangdiyu

import "maple/combat"

var data = combat.Gear{
	ID: "1468911", Name: "无光低语", Slot: "weapon",
	Levels:      map[int]combat.Stats{15: {Overlimit: 320}},
	ItemElement: "dark", ItemElementBonus: .36,
	ItemAffixes: map[string][7]int{
		"超限强度":  {2, 3, 3, 4, 4, 4, 4},
		"超限会心率": {0, 0, 1, 1, 1, 1, 3},
		"累势":    {0, 0, 0, 0, 1, 3, 3},
	},
}
