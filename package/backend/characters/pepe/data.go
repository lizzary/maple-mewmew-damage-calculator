package pepe

import (
	"maple/characters/progression"
	"maple/combat"
)

// 10100801–04。聚气时对应帧改为跳转 10100842，衔接时点相同。
var lightFrames = [...]int{15, 35, 36, 93}

// 10100842 各段长按至第 30 帧才转入 10100843，提前松手会转回轻击。
// 收招没有通用 allowAttack，按最早允许接续下一段的 allowSkill1 桥接计时。
var empoweredFrames = [...]int{30 + 25, 30 + 25, 30 + 61, 30 + 90}

const (
	heavyFrames = 55  // 10100810
	eFrames     = 100 // 10100812
	qFrames     = 235 // 10100813
	entryFrames = 120 // 10100821
)

var (
	qTimeStop     = combat.StopMS(combat.FramesMS(167)) // 10100813
	entryTimeStop = combat.StopMS(combat.FramesMS(50))  // 10100821
)

// 公测客户端 3217420 的基础等级面板，未叠加临阶。百分比技能表按游戏等级从 1 开始。
var levels = map[int]combat.Stats{
	1:   {HP: 243, Attack: 50, Defense: 2, Overlimit: 6, CritRate: 0.05, CritDamage: 1.5},
	10:  {HP: 417, Attack: 86, Defense: 11, Overlimit: 15, CritRate: 0.05, CritDamage: 1.5},
	20:  {HP: 614, Attack: 126, Defense: 21, Overlimit: 25, CritRate: 0.05, CritDamage: 1.5},
	30:  {HP: 862, Attack: 177, Defense: 31, Overlimit: 35, CritRate: 0.05, CritDamage: 1.5},
	40:  {HP: 1111, Attack: 227, Defense: 41, Overlimit: 50, CritRate: 0.05, CritDamage: 1.5},
	50:  {HP: 1505, Attack: 308, Defense: 59, Overlimit: 70, CritRate: 0.05, CritDamage: 1.5},
	60:  {HP: 1898, Attack: 389, Defense: 78, Overlimit: 90, CritRate: 0.05, CritDamage: 1.5},
	70:  {HP: 2295, Attack: 469, Defense: 98, Overlimit: 110, CritRate: 0.05, CritDamage: 1.5},
	80:  {HP: 2739, Attack: 560, Defense: 118, Overlimit: 140, CritRate: 0.05, CritDamage: 1.5},
	90:  {HP: 3187, Attack: 651, Defense: 137, Overlimit: 170, CritRate: 0.05, CritDamage: 1.5},
	100: {HP: 3585, Attack: 731, Defense: 157, Overlimit: 200, CritRate: 0.05, CritDamage: 1.5},
}

var skills = map[string][]float64{
	"light":       progression.Percentages(322),
	"heavy":       progression.Percentages(60),
	"e":           progression.Percentages(180),
	"eLight":      progression.Percentages(180),
	"q":           progression.Percentages(950),
	"qLight":      progression.Percentages(375),
	"entry":       progression.Percentages(250),
	"light1":      progression.Percentages(25),
	"light2":      progression.Percentages(55),
	"light3":      progression.Percentages(64),
	"light4":      progression.Percentages(178),
	"heavyEarth1": progression.Percentages(135),
	"heavyEarth2": progression.Percentages(200),
	"heavyEarth3": progression.Percentages(240),
	"heavyEarth4": progression.Percentages(300),
	"heavyLight1": progression.Percentages(100),
	"heavyLight2": progression.Percentages(100),
	"heavyLight3": progression.Percentages(120),
	"heavyLight4": progression.Percentages(250),
}

// CN_PC_3217420 hero 101008, numeric.ranks. Each row includes the five runes of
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
	JointStrike: combat.JointStrikeHit{BasePercent: 40, EnergyGain: 2, KiboEnergyGain: 7.8, AttackFrames: 60}, // 101008140

	Favorability: favorabilityBonus,
	Tunings: []combat.Tuning{
		{Name: "抱竹吐纳", Description: "星鸣技命中后，目标防御力降低20%，自身攻击力提高20%，持续10秒。"},
		{Name: "松心调气", Description: "星携技后获得阴阳聚气，并提高20%暴击率，持续10秒。"},
		{Name: "伏身守势", Description: "攻击力+50，受到伤害-5%，地属性伤害+8%。", Attack: 50, Bonuses: []combat.Buff{{Reduction: .05}, {Element: "earth", ElementalDamage: .08}}},
		{Name: "圆腹纳元", Description: "阴阳聚气期间防御力提高30%，暴击伤害提高50%。"},
		{Name: "一炁两色", Description: "攻击力+50，暴击率+4%，光属性伤害+8%。", Attack: 50, Bonuses: []combat.Buff{{CritRate: .04}, {Element: "light", ElementalDamage: .08}}},
		{Name: "黑白合息", Description: "强化重击伤害倍率提高35%。"},
	},
	Ascensions: ascensions,
	ID:         "pepe", Name: "佩佩", Role: "爆发", Element: "earth", Elements: []string{"earth", "light"},
	Levels: levels, Skills: skills, BreakPower: 560,
	Resources: map[string]combat.Resource{
		"light1": {EnergyGain: .5, KiboEnergyGain: 1.95, ToughnessRatio: .125},
		"light2": {EnergyGain: 2 * .5799, KiboEnergyGain: 2 * 2.2799, ToughnessRatio: 2 * .1458, Hits: 2},
		"light3": {EnergyGain: 4 * .3, KiboEnergyGain: 4 * 1.1699, ToughnessRatio: 4 * .075, Hits: 4},
		"light4": {EnergyGain: 7 * .4399, KiboEnergyGain: 7 * 1.73, ToughnessRatio: 7 * .1107, Hits: 7},
		"heavy":  {EnergyGain: 4 * .46, KiboEnergyGain: 4 * 1.7899, ToughnessRatio: 4 * .1145, Hits: 4},
		// 10100843 的地伤替换元素 182/184/186/188 只提高伤害，削韧与回能不变。
		"empowered1":      {EnergyGain: .92, KiboEnergyGain: 3.5799, ToughnessRatio: .2291},
		"empowered1Light": {EnergyGain: .92, KiboEnergyGain: 3.5799, ToughnessRatio: .2291, Element: "light"},
		"empowered2":      {EnergyGain: .92, KiboEnergyGain: 3.5799, ToughnessRatio: .2291},
		"empowered2Light": {EnergyGain: .92, KiboEnergyGain: 3.5799, ToughnessRatio: .2291, Element: "light"},
		"empowered3":      {EnergyGain: 3 * .6, KiboEnergyGain: 3 * 2.3399, ToughnessRatio: 3 * .15, Hits: 3},
		"empowered3Light": {EnergyGain: 2 * .6, KiboEnergyGain: 2 * 2.3399, ToughnessRatio: 2 * .15, Hits: 2, Element: "light"},
		"empowered4":      {EnergyGain: 4 * .4399, KiboEnergyGain: 4 * 1.73, ToughnessRatio: 4 * .1111, Hits: 4},
		"empowered4Light": {EnergyGain: 5 * .4399, KiboEnergyGain: 5 * 1.73, ToughnessRatio: 5 * .1111, Hits: 5, Element: "light"},
		"e":               {EnergyGain: .3, KiboEnergyGain: 1.1799, ToughnessRatio: .0757},
		"eTail":           {EnergyGain: 4 * .3, KiboEnergyGain: 4 * 1.1799, ToughnessRatio: 4 * .0757, Hits: 4},
		"eLight":          {EnergyGain: 6 * .3, KiboEnergyGain: 6 * 1.1799, ToughnessRatio: 6 * .0757, Hits: 6, Element: "light"},
		// 10100813 弹体接触次数随目标变化。按木桩全中，以 1 级地伤 950% 反推
		// 080 命中七次（7×75+300+125），另计 084 或 190、088 各一次。光伤为 081、087。
		"q":         {ToughnessRatio: 7 * .2447, Hits: 7},
		"qTail":     {ToughnessRatio: 2 * .2447, Hits: 2},
		"qLight":    {ToughnessRatio: .2447, Element: "light"},
		"entry":     {EnergyGain: .8799, KiboEnergyGain: 3.41, ToughnessRatio: .2187},
		"entryTail": {EnergyGain: 3 * .8799, KiboEnergyGain: 3 * 3.41, ToughnessRatio: 3 * .2187, Hits: 3},
	},
	New: func(b combat.Build) combat.Card {
		return &card{tuning: b.Tuning, skillLevels: ascensions[b.Ascension].SkillLevels}
	},
}
