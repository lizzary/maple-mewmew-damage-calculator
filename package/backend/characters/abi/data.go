package abi

import "maple/combat"

// 客户端 3217420 的基础成长面板和定弦 0 技能百分比。附加效果随所属动作的技能等级成长。
var levels = map[int]combat.Stats{
	1:   {HP: 257, Attack: 54, Defense: 3, Overlimit: 5.7, CritRate: 0.05, CritDamage: 1.5},
	10:  {HP: 441, Attack: 93, Defense: 12, Overlimit: 14.25, CritRate: 0.05, CritDamage: 1.5},
	20:  {HP: 650, Attack: 136, Defense: 23, Overlimit: 23.75, CritRate: 0.05, CritDamage: 1.5},
	30:  {HP: 912, Attack: 190, Defense: 33, Overlimit: 33.25, CritRate: 0.05, CritDamage: 1.5},
	40:  {HP: 1176, Attack: 244, Defense: 44, Overlimit: 47.5, CritRate: 0.05, CritDamage: 1.5},
	50:  {HP: 1592, Attack: 331, Defense: 63, Overlimit: 66.5, CritRate: 0.05, CritDamage: 1.5},
	60:  {HP: 2008, Attack: 418, Defense: 84, Overlimit: 85.5, CritRate: 0.05, CritDamage: 1.5},
	70:  {HP: 2428, Attack: 505, Defense: 105, Overlimit: 104.5, CritRate: 0.05, CritDamage: 1.5},
	80:  {HP: 2898, Attack: 602, Defense: 126, Overlimit: 133, CritRate: 0.05, CritDamage: 1.5},
	90:  {HP: 3372, Attack: 700, Defense: 147, Overlimit: 161.5, CritRate: 0.05, CritDamage: 1.5},
	100: {HP: 3794, Attack: 786, Defense: 168, Overlimit: 190, CritRate: 0.05, CritDamage: 1.5},
}
var skills = map[string][]float64{
	"light":         {269, 296, 323, 350, 377, 404, 430, 457, 484, 511, 538, 565},
	"heavy":         {120, 132, 144, 156, 168, 180, 192, 204, 216, 228, 240, 252},
	"heavy2":        {160, 176, 192, 208, 224, 240, 256, 272, 288, 304, 320, 336},
	"heavy3a":       {120, 132, 144, 156, 168, 180, 192, 204, 216, 228, 240, 252},
	"heavy3b":       {180, 198, 216, 234, 252, 270, 288, 306, 324, 342, 360, 378},
	"heavy3c":       {320, 352, 384, 416, 448, 480, 512, 544, 576, 608, 640, 672},
	"e":             {180, 198, 216, 234, 252, 270, 288, 306, 324, 342, 360, 378},
	"q":             {1170, 1287, 1404, 1521, 1638, 1755, 1872, 1989, 2106, 2223, 2340, 2457},
	"vulnerability": {15, 17, 18, 20, 21, 23, 24, 26, 27, 29, 30, 32},
	"entry":         {125, 138, 150, 163, 175, 188, 200, 213, 225, 238, 250, 263},
}
var Definition = combat.Character{
	ID: "abi", Name: "阿比", Role: "破坏", Element: "water", Elements: []string{"water", "wood"},
	Levels: levels, Skills: skills, BreakPower: 770,
	Resources: map[string]combat.Resource{
		"light": {EnergyGain: combat.Missing, ToughnessRatio: combat.Missing},
		"heavy": {EnergyGain: 2.44, ToughnessRatio: .608}, "heavy2": {EnergyGain: 4.72, ToughnessRatio: .4332},
		"heavy3": {EnergyGain: combat.Missing, ToughnessRatio: combat.Missing},
		// 三型基础削韧未定，仅计 423 替换 125 的引爆增量（121.77% − 10.62%）。
		"heavy3Break": {EnergyGain: combat.Missing, ToughnessRatio: 1.1115},
		"e":           {EnergyGain: 9.14, ToughnessRatio: 1.0332},
		// 11 × 70% + 400% 闭合技能总倍率；有印记时 424 替换 150 的最后一击。
		"q": {ToughnessRatio: 11*.184 + .184}, "qBreak": {ToughnessRatio: 11*.184 + 2.4356},
		"entry": {EnergyGain: 2.5196, ToughnessRatio: .6248},
	},
	New: func(b combat.Build) combat.Card { return &card{levels: b.Skills} },
}
