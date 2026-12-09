package hanyuezhuizhi

import "maple/combat"

var data = combat.Gear{
	ID: "1461211", Name: "寒月坠枝", Set: "星月齐音", Slot: "earring",
	Levels:      map[int]combat.Stats{15: {Overlimit: 320}},
	ItemElement: "ice", ItemElementBonus: .36,
	ItemAffixes: map[string][7]int{
		"累势":   {2, 2, 2, 3, 3, 3, 3},
		"疾转":   {0, 1, 1, 1, 1, 1, 2},
		"超限强度": {0, 0, 1, 1, 3, 3, 3},
		"凶蚀":   {0, 0, 0, 0, 0, 1, 1},
	},
}
