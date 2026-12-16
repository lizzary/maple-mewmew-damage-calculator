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

// CN_PC_3217420 hero 107003, numeric.ranks. Each row includes the five runes of
// that rank and the promotion bonuses from completed earlier ranks.
var ascensions = []combat.Ascension{
	0:  combat.NewAscension(0, 0, 0, 0, 0, 1, 1, 1, 1),
	1:  combat.NewAscension(5, 60, 20, 2, 0, 2, 1, 1, 2),
	2:  combat.NewAscension(5, 200, 64, 8, 0, 3, 2, 1, 2),
	3:  combat.NewAscension(5, 360, 104, 13, 0, 3, 3, 2, 3),
	4:  combat.NewAscension(5, 540, 144, 20, 0, 4, 3, 3, 4),
	5:  combat.NewAscension(5, 700, 188, 29, 0, 5, 4, 4, 4),
	6:  combat.NewAscension(5, 920, 240, 35, 0, 5, 5, 5, 5),
	7:  combat.NewAscension(5, 1060, 300, 45, 0, 7, 5, 7, 5),
	8:  combat.NewAscension(5, 1280, 360, 53, 0, 9, 5, 7, 7),
	9:  combat.NewAscension(5, 1520, 420, 69, 0, 9, 9, 7, 7),
	10: combat.NewAscension(5, 1820, 468, 85, 0, 11, 9, 9, 9),
	11: combat.NewAscension(5, 2100, 536, 101, 0, 11, 11, 9, 11),
	12: combat.NewAscension(5, 2460, 604, 117, 0, 11, 11, 11, 11),
}

var favorabilityBonus = combat.FavorabilityBonus{HP: 110, Attack: 18}

var Definition = combat.Character{
	Favorability: favorabilityBonus,
	Tunings: []combat.Tuning{
		{Name: "阿比咕噜噜", Description: "星携技后韧性提高1级，受到伤害降低80%，持续8秒。架势破坏效率提高20%。", Bonuses: []combat.Buff{{BreakEfficiency: .20}}},
		{Name: "阿比扑过去", Description: "超限命中后星鸣技冷却减少3秒，伤害提高12%，持续10秒，15秒内至多触发1次。"},
		{Name: "阿比咔嚓咔嚓", Description: "攻击力+50，破韧值+50，架势破坏效率+8%。", Attack: 50, BreakPower: 50, Bonuses: []combat.Buff{{BreakEfficiency: .08}}},
		{Name: "阿比肚肚圆滚滚", Description: "攻击命中后回复15点星决蓄能，20秒内至多触发1次。重击伤害倍率提高10%。"},
		{Name: "阿比吃饱了", Description: "攻击力+50，能量回复增幅+5%，水属性伤害+8%。", Attack: 50, Bonuses: []combat.Buff{{EnergyRecharge: .05}, {Element: "water", ElementalDamage: .08}}},
		{Name: "阿比大胃王", Description: "施放重击或星决技时全队重击伤害提高18%，持续24秒。"},
	},
	Ascensions: ascensions,
	ID:         "abi", Name: "阿比", Role: "破坏", Element: "water", Elements: []string{"water", "wood"},
	Levels: levels, Skills: skills, BreakPower: 770,
	Resources: map[string]combat.Resource{
		// 3217420 阿比快打：普攻四段对应 10700301–04，末段含 252 和 132 两击。
		"light1":    {EnergyGain: 3 * .34, ToughnessRatio: 3 * .0861, Hits: 3},
		"light2":    {EnergyGain: 6 * .17, ToughnessRatio: 6 * .043, Hits: 6},
		"light3":    {EnergyGain: 3 * .3899, ToughnessRatio: 3 * .0972, Hits: 3},
		"light4":    {EnergyGain: 2 * .8799, ToughnessRatio: 2 * .2208, Hits: 2},
		"heavy":     {EnergyGain: .61, ToughnessRatio: .152},
		"heavyTail": {EnergyGain: 3 * .61, ToughnessRatio: 3 * .152, Hits: 3},
		"heavy2":    {EnergyGain: 4 * .43, ToughnessRatio: 4 * .1083, Hits: 4},
		// 17199194477010000 三型末组第 207 帧 190 消印，首击 125→423；
		// 209/211/213 帧仍为 125。三型及 Q 的强化击保留 301、303 标签。
		"heavy3a":      {EnergyGain: 10 * .43, ToughnessRatio: 10 * .1062, Hits: 10},
		"heavy3b":      {EnergyGain: 6 * .43, ToughnessRatio: 6 * .1062, Hits: 6},
		"heavy3c":      {EnergyGain: .43, ToughnessRatio: .1062},
		"heavy3cBreak": {EnergyGain: .43, ToughnessRatio: 1.2177},
		"heavy3Tail":   {EnergyGain: 3 * .43, ToughnessRatio: 3 * .1062, Hits: 3},
		"e":            {EnergyGain: 9 * .46, ToughnessRatio: 9 * .1148, Hits: 9},
		// 10700313 为 084×11 和终结一击（150 或 424）。
		"q":           {ToughnessRatio: 11 * .184, Hits: 11},
		"qFinal":      {ToughnessRatio: .184},
		"qFinalBreak": {ToughnessRatio: 2.4356},
		"entry":       {EnergyGain: 4 * .6299, ToughnessRatio: 4 * .1562, Hits: 4},
	},
	New: func(b combat.Build) combat.Card {
		return &card{tuning: b.Tuning, levels: ascensions[b.Ascension].SkillLevels}
	},
}
