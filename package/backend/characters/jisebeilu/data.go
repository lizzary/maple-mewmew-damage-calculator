package jisebeilu

import "maple/combat"

// 公测客户端 3217420 的基础成长面板和定弦 0 技能数据。技能表中 100 表示 100%。
var levels = map[int]combat.Stats{
	1:   {HP: 244, Attack: 45, Defense: 3, Overlimit: 6.06, CritRate: .05, CritDamage: 1.5},
	10:  {HP: 419, Attack: 78, Defense: 12, Overlimit: 15.15, CritRate: .05, CritDamage: 1.5},
	20:  {HP: 617, Attack: 114, Defense: 22, Overlimit: 25.25, CritRate: .05, CritDamage: 1.5},
	30:  {HP: 866, Attack: 159, Defense: 32, Overlimit: 35.35, CritRate: .05, CritDamage: 1.5},
	40:  {HP: 1116, Attack: 204, Defense: 42, Overlimit: 50.5, CritRate: .05, CritDamage: 1.5},
	50:  {HP: 1511, Attack: 276, Defense: 60, Overlimit: 70.7, CritRate: .05, CritDamage: 1.5},
	60:  {HP: 1906, Attack: 349, Defense: 80, Overlimit: 90.9, CritRate: .05, CritDamage: 1.5},
	70:  {HP: 2304, Attack: 421, Defense: 100, Overlimit: 111.1, CritRate: .05, CritDamage: 1.5},
	80:  {HP: 2750, Attack: 502, Defense: 120, Overlimit: 141.4, CritRate: .05, CritDamage: 1.5},
	90:  {HP: 3200, Attack: 583, Defense: 140, Overlimit: 171.7, CritRate: .05, CritDamage: 1.5},
	100: {HP: 3600, Attack: 656, Defense: 160, Overlimit: 202, CritRate: .05, CritDamage: 1.5},
}

var skills = map[string][]float64{
	"light":       {381, 419, 457, 495, 533, 572, 610, 648, 686, 724, 762, 800},
	"heavy":       {61, 67, 73, 79, 85, 92, 98, 104, 110, 116, 122, 128},
	"heavy2":      {195, 215, 234, 254, 273, 293, 312, 332, 351, 371, 390, 410},
	"heavy3":      {290, 319, 348, 377, 406, 435, 464, 493, 522, 551, 580, 609},
	"e":           {310, 341, 372, 403, 434, 465, 496, 527, 558, 589, 620, 651},
	"q":           {1060, 1166, 1272, 1378, 1484, 1590, 1696, 1802, 1908, 2014, 2120, 2226},
	"breakAttack": {15, 17, 18, 20, 21, 23, 24, 26, 27, 29, 30, 32},
	"entry":       {258, 284, 310, 335, 361, 387, 413, 439, 464, 490, 516, 542},
	"light1":      {30, 33, 36, 39, 42, 45, 48, 51, 54, 57, 60, 63},
	"light2":      {50, 55, 60, 65, 70, 75, 80, 85, 90, 95, 100, 105},
	"light3":      {107, 117.7, 128.4, 139.1, 149.8, 160.5, 171.2, 181.9, 192.6, 203.3, 214, 224.7},
	"light4":      {66, 72.6, 79.2, 85.8, 92.4, 99, 105.6, 112.2, 118.8, 125.4, 132, 138.6},
	"light5":      {128, 140.8, 153.6, 166.4, 179.2, 192, 204.8, 217.6, 230.4, 243.2, 256, 268.8},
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
		"light1": {EnergyGain: 1.83, ToughnessRatio: .4583},
		"light2": {EnergyGain: 1.84, ToughnessRatio: .4582},
		"light3": {EnergyGain: 3 * .6999, ToughnessRatio: 3 * .175},
		"light4": {EnergyGain: 3 * .4, ToughnessRatio: .30},
		"light5": {EnergyGain: 8 * .27, ToughnessRatio: 8 * .0677},
		"heavy":  {EnergyGain: 5 * .6399, ToughnessRatio: .80},
		// 满蓄二型：四次 30% 和一次 75%。引爆时结尾的削韧由 22.66% 变为 62.56%。
		"heavy2":      {EnergyGain: 5 * .91, ToughnessRatio: 5 * .2266},
		"heavy2Break": {ToughnessRatio: .6256 - .2266},
		// 三型满蓄的九次 10%、40%、80% 加上两次 40% 闭合 290%。消耗一/两枚印记时替换结尾的削韧。
		"heavy3":      {EnergyGain: 13 * .36, ToughnessRatio: 13 * .0903},
		"heavy3Break": {ToughnessRatio: .3896 - .0903},
		"e":           {EnergyGain: 6 * .4799, ToughnessRatio: 6 * .1194},
		// 星决为三次 100%、三次 90% 和两次 245%；每消耗一枚印记以 122.93% 替换一发的 21.75% 削韧。
		"q":      {ToughnessRatio: 8 * .2175},
		"qBreak": {ToughnessRatio: 1.2293 - .2175},
		"entry":  {EnergyGain: combat.Missing, ToughnessRatio: combat.Missing},
	},
	New: func(b combat.Build) combat.Card {
		return &card{tuning: b.Tuning, levels: ascensions[b.Ascension].SkillLevels}
	},
}
