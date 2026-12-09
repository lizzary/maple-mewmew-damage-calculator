package leiyujige

import "maple/combat"

var data = combat.Gear{
	ID: "1461411", Name: "雷羽疾歌", Set: "星月齐音", Slot: "ring",
	Levels:      map[int]combat.Stats{15: {CooldownReduction: .10}},
	ItemElement: "thunder", ItemElementBonus: .36,
	ItemAffixes: map[string][7]int{
		"超限强度":  {2, 2, 2, 2, 4, 4, 4},
		"超限会心率": {0, 1, 1, 2, 2, 2, 2},
		"强袭·增伤": {0, 0, 1, 1, 1, 2, 2},
		"星移·超限": {0, 0, 0, 0, 0, 0, 2},
	},
}
