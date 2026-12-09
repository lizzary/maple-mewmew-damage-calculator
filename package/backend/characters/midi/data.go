package midi

import "maple/combat"

var lightPortions = [...]float64{30, 60, 80} // 原生单箭 15/20/20%，每段射出 2/3/4 箭。

// 米蒂，公测 3217420 的基础成长面板与角色 108003 各级技能描述。
var levels = map[int]combat.Stats{
	1:   {HP: 242, Attack: 43, Defense: 2, Overlimit: 8.064, CritRate: 0.05, CritDamage: 1.5},
	10:  {HP: 415, Attack: 75, Defense: 11, Overlimit: 20.16, CritRate: 0.05, CritDamage: 1.5},
	20:  {HP: 612, Attack: 110, Defense: 21, Overlimit: 33.6, CritRate: 0.05, CritDamage: 1.5},
	30:  {HP: 859, Attack: 153, Defense: 31, Overlimit: 47.04, CritRate: 0.05, CritDamage: 1.5},
	40:  {HP: 1107, Attack: 197, Defense: 41, Overlimit: 67.2, CritRate: 0.05, CritDamage: 1.5},
	50:  {HP: 1499, Attack: 267, Defense: 59, Overlimit: 94.08, CritRate: 0.05, CritDamage: 1.5},
	60:  {HP: 1891, Attack: 337, Defense: 78, Overlimit: 120.96, CritRate: 0.05, CritDamage: 1.5},
	70:  {HP: 2286, Attack: 407, Defense: 98, Overlimit: 147.84, CritRate: 0.05, CritDamage: 1.5},
	80:  {HP: 2728, Attack: 486, Defense: 118, Overlimit: 188.16, CritRate: 0.05, CritDamage: 1.5},
	90:  {HP: 3175, Attack: 565, Defense: 137, Overlimit: 228.48, CritRate: 0.05, CritDamage: 1.5},
	100: {HP: 3572, Attack: 635, Defense: 157, Overlimit: 268.8, CritRate: 0.05, CritDamage: 1.5},
}

var skills = map[string][]float64{
	"light":  {170, 187, 204, 221, 238, 255, 272, 289, 306, 323, 340, 357},
	"heavy":  {140, 154, 168, 182, 196, 210, 224, 238, 252, 266, 280, 294},
	"hunted": {6, 6, 6, 6, 6, 6, 6, 6, 6, 6, 6, 6},
	"orb":    {8, 8.8, 9.6, 10.4, 11.2, 12, 12.8, 13.6, 14.4, 15.2, 16, 16.8},
	"e":      {210, 231, 252, 273, 294, 315, 336, 357, 378, 399, 420, 441},
	"q":      {340, 374, 408, 442, 476, 510, 544, 578, 612, 646, 680, 714},
	"qArrow": {15, 17, 18, 20, 21, 23, 24, 26, 27, 29, 30, 32},
	"qBonus": {20, 20, 20, 20, 20, 20, 20, 20, 20, 20, 20, 20},
	"exit":   {5, 5.5, 6, 6.5, 7, 7.5, 8, 8.5, 9, 9.5, 10, 10.5},
}

// CN_PC_3217420 hero 108003, numeric.ranks. Each row includes the five runes of
// that rank and the promotion bonuses from completed earlier ranks.
var ascensions = []combat.Ascension{
	0:  combat.NewAscension(0, 0, 0, 0, 0, 1, 1, 1, 1),
	1:  combat.NewAscension(5, 60, 8, 5, 0, 2, 1, 1, 2),
	2:  combat.NewAscension(5, 220, 32, 11, 26, 3, 2, 1, 2),
	3:  combat.NewAscension(5, 380, 52, 16, 58, 3, 3, 2, 3),
	4:  combat.NewAscension(5, 560, 76, 21, 96, 4, 3, 3, 4),
	5:  combat.NewAscension(5, 700, 92, 28, 161, 5, 4, 4, 4),
	6:  combat.NewAscension(5, 880, 108, 38, 206, 5, 5, 5, 5),
	7:  combat.NewAscension(5, 1080, 132, 44, 270, 7, 5, 7, 5),
	8:  combat.NewAscension(5, 1200, 156, 57, 328, 9, 7, 7, 5),
	9:  combat.NewAscension(5, 1480, 184, 71, 379, 9, 9, 7, 7),
	10: combat.NewAscension(5, 1760, 236, 86, 385, 9, 9, 9, 11),
	11: combat.NewAscension(5, 2080, 284, 102, 404, 11, 11, 9, 11),
	12: combat.NewAscension(5, 2420, 340, 119, 423, 11, 11, 11, 11),
}

var Definition = combat.Character{
	Ascensions: ascensions,
	ID:         "midi", Name: "米蒂", Role: "增幅", Element: "thunder", Elements: []string{"thunder"},
	Levels: levels, Skills: skills, BreakPower: 375,
	Resources: map[string]combat.Resource{
		"light1":       {EnergyGain: .5799 * 2, ToughnessRatio: .1458 * 2},
		"light2":       {EnergyGain: .56 * 3, ToughnessRatio: .1388 * 3},
		"light3":       {EnergyGain: .5799 * 4, ToughnessRatio: .1458 * 4},
		"heavy":        {EnergyGain: 2.5699, ToughnessRatio: .6416},
		"chargedHeavy": {EnergyGain: 2.5699 * 3, ToughnessRatio: .6416 * 3},
		"orb":          {ToughnessRatio: .0833},
		"e":            {EnergyGain: .34 * 11, ToughnessRatio: .0848 * 11},
		"q":            {ToughnessRatio: .4166*4 + .0925},
		"exit":         {EnergyGain: .27 * 11, ToughnessRatio: .0681 * 11},
	},
	New: func(b combat.Build) combat.Card { return &card{levels: ascensions[b.Ascension].SkillLevels} },
}
