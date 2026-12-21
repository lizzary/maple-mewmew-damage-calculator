package jisebeilu

import (
	"maple/characters/progression"
	"maple/combat"
)

// 11200101–05 的普攻衔接帧。首段取 17420072585770000 的近身起手。
var lightFrames = [...]int{18, 55, 63, 36, 65}

const (
	heavyFrames = 96 // 11200110，普通重击
	// 二、三型按长按至自动释放，112001166/184 转入 11200141 的分支 1/3。
	heavy2Frames = 99 + 76
	heavy3Frames = 97 + 74
	eFrames      = 86  // 11200112
	qFrames      = 262 // 11200113
	entryFrames  = 119 // 11200121，两条入场轨均无时停。
)

var qTimeStop = combat.StopMS(combat.FramesMS(173)) // 11200113

// 公测客户端 3217420 的基础成长面板和定弦 0 技能数据。技能表中 100 表示 100%。
var levels = map[int]combat.Stats{
	1:   {HP: 244, Attack: 45, Defense: 3, Overlimit: 6.06, CritRate: .05, CritDamage: 1.5},
	10:  {HP: 419, Attack: 77, Defense: 12, Overlimit: 15.15, CritRate: .05, CritDamage: 1.5},
	20:  {HP: 617, Attack: 113, Defense: 22, Overlimit: 25.25, CritRate: .05, CritDamage: 1.5},
	30:  {HP: 866, Attack: 158, Defense: 32, Overlimit: 35.35, CritRate: .05, CritDamage: 1.5},
	40:  {HP: 1116, Attack: 204, Defense: 42, Overlimit: 50.5, CritRate: .05, CritDamage: 1.5},
	50:  {HP: 1511, Attack: 276, Defense: 60, Overlimit: 70.7, CritRate: .05, CritDamage: 1.5},
	60:  {HP: 1906, Attack: 348, Defense: 80, Overlimit: 90.9, CritRate: .05, CritDamage: 1.5},
	70:  {HP: 2304, Attack: 420, Defense: 100, Overlimit: 111.1, CritRate: .05, CritDamage: 1.5},
	80:  {HP: 2750, Attack: 502, Defense: 120, Overlimit: 141.4, CritRate: .05, CritDamage: 1.5},
	90:  {HP: 3200, Attack: 583, Defense: 140, Overlimit: 171.7, CritRate: .05, CritDamage: 1.5},
	100: {HP: 3600, Attack: 655, Defense: 160, Overlimit: 202, CritRate: .05, CritDamage: 1.5},
}

var skills = map[string][]float64{
	"light":       progression.Percentages(381),
	"heavy":       progression.Percentages(61),
	"heavy2":      progression.Percentages(195),
	"heavy3":      progression.Percentages(290),
	"e":           progression.Percentages(310),
	"q":           progression.Percentages(1060),
	"breakAttack": progression.Percentages(15),
	"entry":       progression.Percentages(258),
	"light1":      progression.Percentages(30),
	"light2":      progression.Percentages(50),
	"light3":      progression.Percentages(107),
	"light4":      progression.Percentages(66),
	"light5":      progression.Percentages(128),
}

// CN_PC_3217420 hero 112001, numeric.ranks. Each row includes the five runes of
// that rank and the promotion bonuses from completed earlier ranks.
var ascensions = []combat.Ascension{
	0:  combat.NewAscension(0, 0, 0, 0, 0, 1, 1, 1, 1),
	1:  combat.NewAscension(5, 60, 20, 2, 0, 2, 1, 1, 2),
	2:  combat.NewAscension(5, 200, 64, 8, 0, 3, 2, 1, 2),
	3:  combat.NewAscension(5, 380, 100, 13, 0, 3, 3, 2, 3),
	4:  combat.NewAscension(5, 560, 140, 20, 0, 4, 3, 3, 4),
	5:  combat.NewAscension(5, 720, 184, 29, 0, 5, 4, 4, 4),
	6:  combat.NewAscension(5, 940, 236, 35, 0, 5, 5, 5, 5),
	7:  combat.NewAscension(5, 1080, 296, 45, 0, 7, 5, 7, 5),
	8:  combat.NewAscension(5, 1300, 356, 53, 0, 9, 5, 7, 7),
	9:  combat.NewAscension(5, 1540, 416, 69, 0, 9, 9, 7, 7),
	10: combat.NewAscension(5, 1840, 464, 85, 0, 11, 9, 9, 9),
	11: combat.NewAscension(5, 2120, 532, 101, 0, 11, 11, 9, 11),
	12: combat.NewAscension(5, 2480, 600, 117, 0, 11, 11, 11, 11),
}

var favorabilityBonus = combat.FavorabilityBonus{HP: 110, Attack: 18}

var Definition = combat.Character{
	JointStrike: combat.JointStrikeHit{BasePercent: 900, EnergyGain: 1.33, KiboEnergyGain: 5.1999, AttackFrames: 62}, // 112001251

	Favorability: favorabilityBonus,
	Tunings: []combat.Tuning{
		{Name: "向您致以问候", Description: "星携技后架势破坏效率提高20%，持续15秒。星鸣技后可派生重击第三型。"},
		{Name: "有什么可以帮您？", Description: "星携技、完美招架、星鸣技或派生重击命中后，雷属性伤害提高9%，受到伤害降低25%，持续15秒，至多3层。"},
		{Name: "还有什么吩咐吗？", Description: "攻击力+50，破韧值+50，架势破坏效率+8%。", Attack: 50, BreakPower: 50, Bonuses: []combat.Buff{{BreakEfficiency: .08}}},
		{Name: "我会负责善后", Description: "每次超限命中使目标架势被破坏效率提高6%，持续24秒，至多3层。"},
		{Name: "如您所愿", Description: "攻击力+50，受到伤害-5%，雷属性伤害+8%。", Attack: 50, Bonuses: []combat.Buff{{Reduction: .05}, {Element: "thunder", ElementalDamage: .08}}},
		{Name: "请·用·餐", Description: "星决技消耗印记时全队暴击率提高8%，暴击伤害提高16%，持续24秒。"},
	},
	Ascensions: ascensions,
	ID:         "jisebeilu", Name: "姬瑟贝露", Role: "破坏", Element: "thunder", Elements: []string{"thunder", "dark"},
	Levels: levels, Skills: skills, BreakPower: 770,
	Resources: map[string]combat.Resource{
		// 3217420 女仆的清扫五段普攻共 17 击。11200121 入场为 216、221、227 合计九击和 266 一击。
		"light1": {EnergyGain: 1.83, KiboEnergyGain: 7.15, ToughnessRatio: .4583},
		"light2": {EnergyGain: 2 * .92, KiboEnergyGain: 2 * 3.5799, ToughnessRatio: 2 * .2291, Hits: 2},
		"light3": {EnergyGain: 3 * .6999, KiboEnergyGain: 3 * 2.73, ToughnessRatio: 3 * .175, Hits: 3},
		"light4": {EnergyGain: 3 * .4, KiboEnergyGain: 3 * 1.5599, ToughnessRatio: 3 * .10, Hits: 3},
		"light5": {EnergyGain: 8 * .27, KiboEnergyGain: 8 * 1.0599, ToughnessRatio: 8 * .0677, Hits: 8},
		"heavy":  {EnergyGain: 5 * .6399, KiboEnergyGain: 5 * 2.5, ToughnessRatio: 5 * .16, Hits: 5},
		// 11200141 释放段逐击调用，无 301 标签。二型第三击 263 → 304，
		// 三型末两击 196 → 270。只有 11200110 蓄力九击带 301。
		"heavy2":       {EnergyGain: .91, KiboEnergyGain: 3.5399, ToughnessRatio: .2266, Untagged: true},
		"heavy2Break":  {EnergyGain: .91, KiboEnergyGain: 3.5399, ToughnessRatio: .6256, Untagged: true},
		"heavy3Charge": {EnergyGain: 9 * .36, KiboEnergyGain: 9 * 1.4099, ToughnessRatio: 9 * .0903, Hits: 9},
		"heavy3":       {EnergyGain: .36, KiboEnergyGain: 1.4099, ToughnessRatio: .0903, Untagged: true},
		"heavy3Break":  {EnergyGain: .36, KiboEnergyGain: 1.4099, ToughnessRatio: .3896, Untagged: true},
		"e":            {EnergyGain: 6 * .4799, KiboEnergyGain: 6 * 1.86, ToughnessRatio: 6 * .1194, Hits: 6},
		// 11200113 的两个 245% 元素每消耗一枚印记替换一击（265 → 261）。
		"qTriple": {ToughnessRatio: 3 * .2175, Hits: 3},
		"q":       {ToughnessRatio: .2175},
		"qBreak":  {ToughnessRatio: 1.2293},
		"entry":   {EnergyGain: 10 * .40, KiboEnergyGain: 10 * 1.5499, ToughnessRatio: 10 * .0991, Hits: 10},
	},
	New: func(b combat.Build) combat.Card {
		return &card{tuning: b.Tuning, levels: ascensions[b.Ascension].SkillLevels}
	},
}
