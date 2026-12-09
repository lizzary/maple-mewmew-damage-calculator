package binghezhouduan

import "maple/combat"

var data = combat.Gear{
	ID: "1461511", Name: "冰河骤断", Set: "星月齐音", Slot: "ring",
	Levels:      map[int]combat.Stats{15: {CooldownReduction: .10}},
	ItemElement: "ice", ItemElementBonus: .36,
	ItemAffixes: map[string][7]int{
		"超限会心率": {2, 2, 3, 3, 3, 3, 3},
		"疾转":    {0, 1, 1, 2, 2, 2, 2},
		"绝地":    {0, 0, 0, 0, 2, 2, 4},
		"凶蚀":    {0, 0, 0, 0, 0, 2, 2},
	},
}
