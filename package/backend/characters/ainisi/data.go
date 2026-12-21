package ainisi

import (
	"maple/characters/progression"
	"maple/combat"
)

// 11200201–03 轻击直连和恢复普攻的帧。11200210 二型的两条分轨
// 17496295860260000、17749600948180000 均在第 158 帧开放普攻。
var lightFrames = [...]int{11, 25, 101}

const (
	heavyFrames  = 65
	heavy2Frames = 158
	eFrames      = 58  // 11200212 第 55 帧仅开放其他动作
	qFrames      = 173 // 11200213
)

var qTimeStop = combat.StopMS(combat.FramesMS(125)) // 11200213

// 公测客户端 3217420，角色 112002。轻击逐段倍率由各段原生伤害与命中数合计。
var levels = map[int]combat.Stats{
	1:   {HP: 252, Attack: 43, Defense: 3, Overlimit: 7.2, CritRate: .05, CritDamage: 1.5},
	10:  {HP: 434, Attack: 74, Defense: 12, Overlimit: 18, CritRate: .05, CritDamage: 1.5},
	20:  {HP: 639, Attack: 109, Defense: 22, Overlimit: 30, CritRate: .05, CritDamage: 1.5},
	30:  {HP: 897, Attack: 153, Defense: 32, Overlimit: 42, CritRate: .05, CritDamage: 1.5},
	40:  {HP: 1156, Attack: 196, Defense: 42, Overlimit: 60, CritRate: .05, CritDamage: 1.5},
	50:  {HP: 1565, Attack: 266, Defense: 60, Overlimit: 84, CritRate: .05, CritDamage: 1.5},
	60:  {HP: 1974, Attack: 336, Defense: 80, Overlimit: 108, CritRate: .05, CritDamage: 1.5},
	70:  {HP: 2387, Attack: 405, Defense: 100, Overlimit: 132, CritRate: .05, CritDamage: 1.5},
	80:  {HP: 2849, Attack: 484, Defense: 120, Overlimit: 168, CritRate: .05, CritDamage: 1.5},
	90:  {HP: 3315, Attack: 562, Defense: 140, Overlimit: 204, CritRate: .05, CritDamage: 1.5},
	100: {HP: 3730, Attack: 632, Defense: 160, Overlimit: 240, CritRate: .05, CritDamage: 1.5},
}

var skills = map[string][]float64{
	"light":      progression.Percentages(139),
	"lightHeal":  {0.3, 0.3, 0.3, 0.3, 0.3, 0.3, 0.3, 0.3, 0.3, 0.3, 0.3, 0.3},
	"heavy":      progression.Percentages(66),
	"heavy2":     progression.Percentages(224),
	"heavyHeal":  {0.3, 0.3, 0.3, 0.3, 0.3, 0.3, 0.3, 0.3, 0.3, 0.3, 0.3, 0.3},
	"e":          progression.Percentages(136),
	"eHeal":      {6, 6, 6, 6, 6, 6, 6, 6, 6, 6, 6, 6},
	"eAttack":    {8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8},
	"q":          progression.Percentages(280),
	"qHeal":      {2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2},
	"heavyBonus": {15, 15, 15, 15, 15, 15, 15, 15, 15, 15, 15, 15},
	"exit":       {8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8},
	"light1":     progression.Percentages(10),
	"light2":     progression.Percentages(24),
	"light3":     progression.Percentages(105),
}

// CN_PC_3217420 hero 112002, numeric.ranks. Each row includes the five runes of
// that rank and the promotion bonuses from completed earlier ranks.
var ascensions = []combat.Ascension{
	0:  combat.NewAscension(0, 0, 0, 0, 0, 1, 1, 1, 1),
	1:  combat.NewAscension(5, 20, 16, 5, 0, 2, 1, 1, 2),
	2:  combat.NewAscension(5, 180, 56, 11, 0, 3, 2, 1, 2),
	3:  combat.NewAscension(5, 380, 92, 15, 0, 3, 3, 2, 3),
	4:  combat.NewAscension(5, 580, 124, 23, 0, 4, 3, 3, 4),
	5:  combat.NewAscension(5, 780, 160, 32, 0, 5, 4, 4, 4),
	6:  combat.NewAscension(5, 1040, 204, 38, 0, 5, 5, 5, 5),
	7:  combat.NewAscension(5, 1220, 260, 47, 0, 5, 5, 7, 7),
	8:  combat.NewAscension(5, 1440, 320, 55, 0, 7, 7, 7, 7),
	9:  combat.NewAscension(5, 1720, 376, 70, 0, 7, 9, 7, 9),
	10: combat.NewAscension(5, 2020, 424, 86, 0, 9, 9, 9, 11),
	11: combat.NewAscension(5, 2340, 484, 102, 0, 11, 11, 9, 11),
	12: combat.NewAscension(5, 2700, 540, 121, 0, 11, 11, 11, 11),
}

var favorabilityBonus = combat.FavorabilityBonus{HP: 110, Attack: 18}

var Definition = combat.Character{
	// 112002053 的伤害属性为光，但标签为 22、37、311，不匹配折光表皮的 38。
	JointStrike: combat.JointStrikeHit{BasePercent: 40, EnergyGain: 2.17, KiboEnergyGain: 8.4499, AttackFrames: 65, NoElementTag: true},

	Favorability: favorabilityBonus,
	Tunings: []combat.Tuning{
		{Name: "浮云与咩呜狼", Description: "艾妮丝的星鸣技冷却时间减少16%，自身星鸣技提供的全队攻击力增幅提高至16%。", CooldownReduction: .16},
		{Name: "西格尼侦探", Description: "艾妮丝施放星鸣技后，可派生重击第二型。以此方式派生的重击命中敌方后，使敌方受到的光属性伤害提高8%，持续24秒。"},
		{Name: "三只小音浮", Description: "治疗加成提高10%，能量回复增幅提高4%。", Bonuses: []combat.Buff{{HealingBonus: .10, EnergyRecharge: .04}}},
		{Name: "大草原上的红宝虫", Description: "艾妮丝施放技能产生治疗效果时，全队重击伤害提高10%，持续24秒。"},
		{Name: "谁动了我的派派糖", Description: "生命值提高600点，治疗加成提高10%。", HP: 600, Bonuses: []combat.Buff{{HealingBonus: .10}}},
		{Name: "小鸣鸟找妈妈", Description: "艾妮丝的星决技触发超限伤害后，提供的全队重击伤害增幅提升至30%，全队各恢复8点星决蓄能。"},
	},
	Ascensions: ascensions,
	ID:         "ainisi", Name: "艾妮丝", Role: "赋予", Element: "light", Elements: []string{"light", "earth"},
	Levels: levels, Skills: skills, BreakPower: 375,
	Resources: map[string]combat.Resource{
		// 112002000/002/008 按发射槽全中，重击 078/116、E 首击和分裂弹、Q 105 分别逐发取整。
		"light1": {EnergyGain: .36, KiboEnergyGain: 2 * 0.72, ToughnessRatio: 2 * .0458, Hits: 2},
		"light2": {EnergyGain: .84, KiboEnergyGain: 3 * 1.08, ToughnessRatio: 3 * .0694, Hits: 3},
		"light3": {EnergyGain: 3.3593, KiboEnergyGain: 7 * 1.8799, ToughnessRatio: 7 * .1202, Hits: 7},
		"heavy":  {EnergyGain: 2.16, KiboEnergyGain: 3 * 2.8199, ToughnessRatio: 3 * .1805, Hits: 3},
		"heavy2": {EnergyGain: 3.3586, KiboEnergyGain: 14 * 0.93, ToughnessRatio: 14 * .0595, Hits: 14},
		"e":      {EnergyGain: 1.85, KiboEnergyGain: 5 * 1.4299, ToughnessRatio: 5 * .0916, Hits: 5},
		"q":      {ToughnessRatio: 8 * .1802, Hits: 8},
		"exit":   {},
	},
	New: func(b combat.Build) combat.Card {
		return &card{tuning: b.Tuning, levels: ascensions[b.Ascension].SkillLevels}
	},
}
