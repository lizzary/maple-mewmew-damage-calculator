package midi

import (
	"maple/characters/progression"
	"maple/combat"
)

// 10800301–03 的普攻衔接帧，第三段取含 095、005 的 17325205236310000。
var lightFrames = [...]int{35, 50, 70}

const (
	// 10800310 分轨 10/16 跳至 10800342，释放后第 25 帧重新开放普攻。
	heavyFrames      = 52 + 25
	quickHeavyFrames = 14 + 25
	eFrames          = 112 // 10800312
	qFrames          = 200 // 10800313
)

var qTimeStop = combat.StopMS(combat.FramesMS(115)) // 10800313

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
	"light":  progression.Percentages(170),
	"heavy":  progression.Percentages(140),
	"hunted": {6, 6, 6, 6, 6, 6, 6, 6, 6, 6, 6, 6},
	"orb":    progression.Percentages(8),
	"e":      progression.Percentages(210),
	"q":      progression.Percentages(340),
	"qArrow": progression.Percentages(15),
	"qBonus": {20, 20, 20, 20, 20, 20, 20, 20, 20, 20, 20, 20},
	"exit":   progression.Percentages(5),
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

var favorabilityBonus = combat.FavorabilityBonus{HP: 110, Attack: 18}

var Definition = combat.Character{
	JointStrike: combat.JointStrikeHit{BasePercent: 40, EnergyGain: 1.6699, KiboEnergyGain: 6.5, AttackFrames: 50}, // 108003132

	Favorability: favorabilityBonus,
	Tunings: []combat.Tuning{
		{Name: "翅膀感受微风", Description: "拥有「蓄电」效果时施放蓄力重击第三段，每有1支箭矢命中敌方，使自身额外恢复2点星决蓄能。米蒂的星鸣技伤害倍率提高8%。"},
		{Name: "心脏砰砰直跳", Description: "米蒂施放星携技命中敌方后，使敌方受到的雷属性伤害提高15%，持续24秒。"},
		{Name: "一跃，腾空", Description: "攻击力提高40点，能量回复增幅提高4%。", Attack: 40, Bonuses: []combat.Buff{{EnergyRecharge: .04}}},
		{Name: "飞越迷雾", Description: "米蒂施放星决技后，大幅缩短下次重击的蓄力时间。下次施放蓄力重击后，全队超限强度提高15%，持续24秒。"},
		{Name: "翻转俯冲", Description: "防御力提高50点，生命值提高600点。", Defense: 50, HP: 600},
		{Name: "向着天边飞去", Description: "拥有「蓄电」效果时，自身雷属性伤害提高20%。"},
	},
	Ascensions: ascensions,
	ID:         "midi", Name: "米蒂", Role: "增幅", Element: "thunder", Elements: []string{"thunder"},
	Levels: levels, Skills: skills, BreakPower: 375,
	Resources: map[string]combat.Resource{
		"light1": {EnergyGain: .5799 * 2, KiboEnergyGain: 2 * 2.2799, ToughnessRatio: .1458 * 2, Hits: 2},
		"light2": {EnergyGain: .56 * 3, KiboEnergyGain: 3 * 2.17, ToughnessRatio: .1388 * 3, Hits: 3},
		"light3": {EnergyGain: .5799 * 4, KiboEnergyGain: 4 * 2.2799, ToughnessRatio: .1458 * 4, Hits: 4},
		// 108003126 满蓄力每支箭一次，129 每颗强闪电球独立放电，没有重击标签。
		"heavy":  {EnergyGain: 2.5699, KiboEnergyGain: 10.01, ToughnessRatio: .6416},
		"orb":    {ToughnessRatio: .0833, Untagged: true},
		"e":      {EnergyGain: .34 * 11, KiboEnergyGain: 11 * 1.32, ToughnessRatio: .0848 * 11, Hits: 11},
		"q":      {ToughnessRatio: .4166 * 4, Hits: 4},
		"qArrow": {ToughnessRatio: .0925},
		"exit":   {EnergyGain: .27 * 11, KiboEnergyGain: 11 * 1.0599, ToughnessRatio: .0681 * 11, Hits: 11},
	},
	New: func(b combat.Build) combat.Card {
		return &card{tuning: b.Tuning, levels: ascensions[b.Ascension].SkillLevels}
	},
}
