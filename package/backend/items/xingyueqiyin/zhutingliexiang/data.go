package zhutingliexiang

import "maple/combat"

var data = combat.Gear{
	ID: "1461111", Name: "逐霆猎响", Set: "星月齐音", Slot: "earring",
	Levels:      map[int]combat.Stats{15: {Overlimit: 320}},
	ItemElement: "thunder", ItemElementBonus: .36,
	ItemAffixes: map[string][7]int{
		"凶蚀":    {2, 2, 2, 2, 2, 4, 4},
		"超限会心率": {0, 1, 1, 2, 4, 4, 4},
		"星移·超限": {0, 0, 1, 1, 1, 1, 2},
	},
}
