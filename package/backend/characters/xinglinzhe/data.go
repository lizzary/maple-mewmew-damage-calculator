package xinglinzhe

import (
	"math/rand/v2"

	"maple/characters/progression"
	"maple/combat"
)

// 19900101–05 的连段窗口，突刺走 19900101 子技能 1 接第三段。
// 派生重击与 E 取能衔接突刺的首帧。
var lightFrames = [lightStages]int{20, 39, 48, 45, 38}

const (
	thrustFrames       = 22
	heavyFrames        = 55 // 19900110
	derivedHeavyFrames = 60
	eFrames            = 53  // 19900112
	qFrames            = 180 // 19900113
)

var qTimeStop = combat.StopMS(combat.FramesMS(102)) // 19900113

const (
	effectDuration = 24000
	lightStages    = 5
)

var levels = map[int]combat.Stats{
	1:   {HP: 242, Attack: 44, Defense: 2, Overlimit: 8.4, CritRate: .05, CritDamage: 1.5},
	10:  {HP: 415, Attack: 76, Defense: 11, Overlimit: 21, CritRate: .05, CritDamage: 1.5},
	20:  {HP: 612, Attack: 112, Defense: 21, Overlimit: 35, CritRate: .05, CritDamage: 1.5},
	30:  {HP: 859, Attack: 156, Defense: 31, Overlimit: 49, CritRate: .05, CritDamage: 1.5},
	40:  {HP: 1107, Attack: 201, Defense: 40, Overlimit: 70, CritRate: .05, CritDamage: 1.5},
	50:  {HP: 1499, Attack: 272, Defense: 58, Overlimit: 98, CritRate: .05, CritDamage: 1.5},
	60:  {HP: 1891, Attack: 343, Defense: 77, Overlimit: 126, CritRate: .05, CritDamage: 1.5},
	70:  {HP: 2286, Attack: 414, Defense: 97, Overlimit: 154, CritRate: .05, CritDamage: 1.5},
	80:  {HP: 2728, Attack: 494, Defense: 116, Overlimit: 196, CritRate: .05, CritDamage: 1.5},
	90:  {HP: 3175, Attack: 575, Defense: 135, Overlimit: 238, CritRate: .05, CritDamage: 1.5},
	100: {HP: 3572, Attack: 646, Defense: 155, Overlimit: 280, CritRate: .05, CritDamage: 1.5},
}

// 公测 199001 / 199002 的逐级正文一致。五段轻击按原生单目标命中组成拆分。
var lightParts = [lightStages]float64{15, 32, 45, 50, 60}
var skills = map[string][]float64{
	"light":        progression.Percentages(202),
	"heavy":        progression.Percentages(40),
	"derivedHeavy": progression.Percentages(126),
	"thrust":       progression.Percentages(15),
	"e":            progression.Percentages(135),
	"q":            progression.Percentages(390),
	"exit":         progression.Percentages(5),
}

// CN_PC_3217420 hero 199001, numeric.ranks. Each row includes the five runes of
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

var favorabilityBonus = combat.FavorabilityBonus{} // 星临者没有角色好感属性奖励。

var Definition = combat.Character{
	JointStrike: combat.JointStrikeHit{BasePercent: 40, EnergyGain: 1.33, KiboEnergyGain: 5.1999, AttackFrames: 50}, // 199001190

	Favorability: favorabilityBonus,
	Tunings: []combat.Tuning{
		{Name: "共振分光", Description: "施放星鸣技或派生重击时，每击命中敌方时，自身恢复1点星决蓄能。星决技伤害倍率提高10%。"},
		{Name: "寂海回澜", Description: "进入战斗后，每5秒恢复2点星决蓄能。施放星鸣技后，自身获得「星临时刻」效果：全属性伤害提高15%，持续24秒。"},
		{Name: "银辉浮影", Description: "攻击力提高50点，防御力提高60点，生命值提高800点。", Attack: 50, Defense: 60, HP: 800},
		{Name: "烬焰遗痕", Description: "天赋技提供的全属性伤害增幅提高至20%。「辉映」效果提供的全队防御穿透效果提高至15%。"},
		{Name: "无垢散絮", Description: "攻击力提高50点，防御力提高60点，生命值提高800点。", Attack: 50, Defense: 60, HP: 800},
		{Name: "星序微明", Description: "施放星决技后，全队获得「星临时刻」效果：全属性伤害提高15%，持续24秒。星决技第一击命中敌方后，恢复5点星决蓄能。星决技伤害倍率提高15%。"},
	},
	Ascensions: ascensions,
	ID:         "xinglinzhe", Name: "星临者", Role: "增幅", Element: "none", Elements: []string{"none"},
	Levels: levels, Skills: skills, BreakPower: 375,
	Resources: map[string]combat.Resource{
		"light1": {EnergyGain: .67, KiboEnergyGain: 2.5999, ToughnessRatio: .1666},
		"light2": {EnergyGain: 4 * .33, KiboEnergyGain: 4 * 1.2699, ToughnessRatio: 4 * .0812, Hits: 4},
		"light3": {EnergyGain: 6 * .27, KiboEnergyGain: 6 * 1.0399, ToughnessRatio: 6 * .0666, Hits: 6},
		"light4": {EnergyGain: 4 * .3799, KiboEnergyGain: 4 * 1.46, ToughnessRatio: 4 * .0937, Hits: 4},
		"light5": {EnergyGain: 5 * .2099, KiboEnergyGain: 5 * 0.8299, ToughnessRatio: 5 * .0533, Hits: 5},
		"heavy":  {EnergyGain: 3 * .61, KiboEnergyGain: 3 * 2.38, ToughnessRatio: 3 * .1527, Hits: 3},
		// 两种九连击的公测总倍率分别为 14%×9 和 15%×9，按满命中累加原生回能和削韧。
		"derivedHeavy": {EnergyGain: 9 * .2199, KiboEnergyGain: 9 * 0.87, ToughnessRatio: 9 * .0555, Hits: 9},
		"e":            {EnergyGain: 9 * .2, KiboEnergyGain: 9 * 0.7799, ToughnessRatio: 9 * .05, Hits: 9},
		// 199001075 属于 19900101 的突刺分支，两种起手均衔接这一击，不并入普通第二段。
		"thrust": {EnergyGain: .73, KiboEnergyGain: 2.8599, ToughnessRatio: .1833},
		"q":      {ToughnessRatio: 6 * .2083, Hits: 6},
		"exit":   {},
	},
	New: func(b combat.Build) combat.Card {
		return &card{tuning: b.Tuning, levels: ascensions[b.Ascension].SkillLevels, random: rand.New(rand.NewPCG(199001, 199002))}
	},
}
