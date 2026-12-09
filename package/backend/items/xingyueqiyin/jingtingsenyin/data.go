package jingtingsenyin

import "maple/combat"

var data = combat.Gear{
	ID: "1461311", Name: "静聆森音", Set: "星月齐音", Slot: "earring",
	Levels:      map[int]combat.Stats{15: {Overlimit: 320}},
	ItemElement: "wind", ItemElementBonus: .36,
	ItemAffixes: map[string][7]int{
		"超限会心率": {2, 2, 3, 3, 4, 4, 4},
		"贯击·增伤": {0, 1, 1, 3, 3, 4, 4},
		"强袭·增伤": {0, 0, 0, 0, 0, 0, 2},
	},
}
