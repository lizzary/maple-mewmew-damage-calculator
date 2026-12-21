package teilala

import (
	"maple/characters/progression"
	"maple/combat"
)

// 10800101–05 前四段取直连下段的窗口，末段取再次开放普攻的帧。
var lightFrames = [...]int{17, 31, 50, 60, 74}

const (
	heavyFrames        = 65  // 10800110
	derivedHeavyFrames = 187 // 17199127754510000 打满十二刺和收尾，跳过提前松手桥接
	eFrames            = 83  // 10800112
	qFrames            = 140 // 10800113 的攻击键先于第 180 帧移动解锁
	entryFrames        = 102 // 10800121
)

var (
	qTimeStop     = combat.StopMS(combat.FramesMS(90)) // 10800113
	entryTimeStop = combat.StopMS(combat.FramesMS(24)) // 10800121
)

// 忒拉拉，公测 3217420 的基础成长面板与角色 108001 各级技能描述。
var levels = map[int]combat.Stats{
	1:   {HP: 242, Attack: 46, Defense: 2, Overlimit: 12.936, CritRate: 0.05, CritDamage: 1.5},
	10:  {HP: 415, Attack: 80, Defense: 11, Overlimit: 32.34, CritRate: 0.05, CritDamage: 1.5},
	20:  {HP: 612, Attack: 117, Defense: 21, Overlimit: 53.9, CritRate: 0.05, CritDamage: 1.5},
	30:  {HP: 859, Attack: 164, Defense: 31, Overlimit: 75.46, CritRate: 0.05, CritDamage: 1.5},
	40:  {HP: 1107, Attack: 211, Defense: 41, Overlimit: 107.8, CritRate: 0.05, CritDamage: 1.5},
	50:  {HP: 1499, Attack: 286, Defense: 59, Overlimit: 150.92, CritRate: 0.05, CritDamage: 1.5},
	60:  {HP: 1891, Attack: 361, Defense: 78, Overlimit: 194.04, CritRate: 0.05, CritDamage: 1.5},
	70:  {HP: 2286, Attack: 435, Defense: 98, Overlimit: 237.16, CritRate: 0.05, CritDamage: 1.5},
	80:  {HP: 2728, Attack: 520, Defense: 118, Overlimit: 301.84, CritRate: 0.05, CritDamage: 1.5},
	90:  {HP: 3175, Attack: 604, Defense: 137, Overlimit: 366.52, CritRate: 0.05, CritDamage: 1.5},
	100: {HP: 3572, Attack: 679, Defense: 157, Overlimit: 431.2, CritRate: 0.05, CritDamage: 1.5},
}

// 10800101–05 全中。第四段采用子技能 1，第五段的 120 在 293 的有印和无印分支各出现一次。
var lightParts = [...]float64{2 * 10, 2*8 + 2*12, 4*6 + 3*16, 4*11 + 4*12, 3*20 + 50}

var skills = map[string][]float64{
	"light":        progression.Percentages(334),
	"heavy":        progression.Percentages(140),
	"derivedHeavy": progression.Percentages(360),
	"e":            progression.Percentages(144),
	"q":            progression.Percentages(50),
	"qWind":        progression.Percentages(160),
	"qStrength":    {20, 20, 20, 20, 20, 20, 20, 20, 20, 20, 20, 20},
	"entry":        progression.Percentages(144),
}

// CN_PC_3217420 hero 108001, numeric.ranks. Each row includes the five runes of
// that rank and the promotion bonuses from completed earlier ranks.
var ascensions = []combat.Ascension{
	0:  combat.NewAscension(0, 0, 0, 0, 0, 1, 1, 1, 1),
	1:  combat.NewAscension(5, 60, 20, 2, 0, 2, 1, 1, 2),
	2:  combat.NewAscension(5, 200, 48, 8, 26, 3, 2, 1, 2),
	3:  combat.NewAscension(5, 360, 68, 13, 58, 3, 3, 2, 3),
	4:  combat.NewAscension(5, 580, 80, 18, 103, 4, 3, 3, 4),
	5:  combat.NewAscension(5, 720, 92, 28, 155, 5, 4, 4, 4),
	6:  combat.NewAscension(5, 920, 108, 35, 213, 5, 5, 5, 5),
	7:  combat.NewAscension(5, 1040, 140, 43, 277, 7, 5, 7, 5),
	8:  combat.NewAscension(5, 1220, 164, 52, 341, 9, 5, 7, 7),
	9:  combat.NewAscension(5, 1460, 196, 67, 392, 9, 9, 7, 7),
	10: combat.NewAscension(5, 1740, 240, 82, 411, 9, 9, 9, 11),
	11: combat.NewAscension(5, 2040, 288, 96, 449, 11, 11, 9, 11),
	12: combat.NewAscension(5, 2400, 352, 111, 462, 11, 11, 11, 11),
}

var favorabilityBonus = combat.FavorabilityBonus{HP: 110, Attack: 18}

var Definition = combat.Character{
	JointStrike: combat.JointStrikeHit{BasePercent: 40, EnergyGain: 1.6699, KiboEnergyGain: 6.5, AttackFrames: 50}, // 108001208

	Favorability: favorabilityBonus,
	Tunings: []combat.Tuning{
		// 训练木桩不攻击，角色始终满血。
		{Name: "平原之风", Description: "忒拉拉自身生命值大于等于生命值上限80%时，自身攻击力提高12%。", Bonuses: []combat.Buff{{Attack: .12}}},
		{Name: "林地之息", Description: "忒拉拉施放星鸣技时，额外获得1枚风印记。获得「炽腾」效果时，自身攻击力提高8%，持续15秒。"},
		{Name: "密林之影", Description: "超限强度提高40点，火属性伤害增幅提高6%。", Overlimit: 40, Bonuses: []combat.Buff{{Element: "fire", ElementalDamage: .06}}},
		{Name: "山地之势", Description: "忒拉拉派生重击的连续戳刺每击命中敌方时，自身额外恢复1点星决蓄能。最后一段命中敌方时，自身防御穿透提高20%，持续24秒。"},
		{Name: "崖谷之啸", Description: "超限强度提高40点，火属性伤害增幅提高6%。", Overlimit: 40, Bonuses: []combat.Buff{{Element: "fire", ElementalDamage: .06}}},
		{Name: "夏露露之牙", Description: "忒拉拉每次获得「炽腾」效果时，自身超限强度提升4%，可叠加3层，持续24秒。"},
	},
	Ascensions: ascensions,
	ID:         "teilala", Name: "忒拉拉", Role: "猛攻", Element: "fire", Elements: []string{"fire", "wind"},
	Levels: levels, Skills: skills, BreakPower: 375,
	Resources: map[string]combat.Resource{
		// 公测 10800101–05 的五段轻击共 25 次接触，整套削韧 184.09%。
		"light1": {EnergyGain: 2 * .28, KiboEnergyGain: 2 * 1.11, ToughnessRatio: 2 * .0708, Hits: 2},
		"light2": {EnergyGain: 4 * .2599, KiboEnergyGain: 4 * 1.0099, ToughnessRatio: 4 * .0645, Hits: 4},
		"light3": {EnergyGain: 7 * .2399, KiboEnergyGain: 7 * 0.93, ToughnessRatio: 7 * .0595, Hits: 7},
		"light4": {EnergyGain: 8 * .25, KiboEnergyGain: 8 * 0.98, ToughnessRatio: 8 * .0625, Hits: 8},
		"light5": {EnergyGain: 4 * .5299, KiboEnergyGain: 4 * 2.0499, ToughnessRatio: 4 * .1312, Hits: 4},
		"heavy":  {EnergyGain: 5 * .43, KiboEnergyGain: 5 * 1.69, ToughnessRatio: 5 * .1083, Hits: 5},
		// 10800110 满长按：连续戳刺 185/187 各六击，收尾 206 三击与 186 一击。
		"derivedHeavy": {EnergyGain: 12 * .33, KiboEnergyGain: 12 * 1.2999, ToughnessRatio: 12 * .0833, Hits: 12},
		"derivedEnd":   {EnergyGain: 4 * .56, KiboEnergyGain: 4 * 2.18, ToughnessRatio: 4 * .1395, Hits: 4},
		"e":            {EnergyGain: .31 * 9, KiboEnergyGain: 9 * 1.2, ToughnessRatio: 9 * .0768, Hits: 9},
		// 267 和 262 的有印、无印分支各自指向同一伤害元素 029 和 246，另有七次直接风伤。
		"q":     {ToughnessRatio: .1296},
		"qWind": {ToughnessRatio: .1296 * 8, Hits: 8, Element: "wind"},
		"entry": {EnergyGain: .3499 * 9, KiboEnergyGain: 9 * 1.36, ToughnessRatio: 9 * .087, Hits: 9},
	},
	New: func(b combat.Build) combat.Card {
		return &card{tuning: b.Tuning, levels: ascensions[b.Ascension].SkillLevels}
	},
}
