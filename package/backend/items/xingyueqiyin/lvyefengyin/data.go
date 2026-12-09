package lvyefengyin

import "maple/combat"

var data = combat.Gear{
	ID: "1461611", Name: "绿野风吟", Set: "星月齐音", Slot: "ring",
	Levels:      map[int]combat.Stats{15: {CooldownReduction: .10}},
	ItemElement: "wind", ItemElementBonus: .36,
	ItemAffixes: map[string][7]int{
		"超限强度":  {2, 2, 2, 2, 4, 4, 4},
		"超限会心率": {0, 1, 1, 2, 2, 2, 2},
		"强袭·增伤": {0, 0, 1, 1, 1, 2, 2},
		"贯击·增伤": {0, 0, 0, 0, 0, 0, 2},
	},
}
