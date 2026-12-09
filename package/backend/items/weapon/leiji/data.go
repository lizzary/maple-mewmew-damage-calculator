package leiji

import "maple/combat"

var data = combat.Gear{
	ID: "1468511", Name: "雷殛", Slot: "weapon",
	Levels:      map[int]combat.Stats{15: {Overlimit: 320}},
	ItemElement: "thunder", ItemElementBonus: .36,
	ItemAffixes: map[string][7]int{
		"超限强度":  {2, 2, 3, 3, 3, 3, 3},
		"累势":    {0, 1, 1, 2, 2, 3, 3},
		"强袭·增伤": {0, 0, 0, 0, 2, 2, 4},
	},
}
