package pengpeng

import (
	"maple/characters/progression"
	"maple/combat"
)

const (
	// 10100701 第 6 帧发射即命中，101007167 自动转入 10100702，后者第 31 帧可接三段。
	light12Frames     = 6 + 31
	light3Frames      = 31  // 10100703
	heavyFrames       = 43  // 10100710 取首个分支 17218174815630000
	heavyFollowFrames = 86  // 10100705
	eFrames           = 204 // 10100712 普通轨
	empoweredEFrames  = 146 // 10100712 强化轨
	qFrames           = 322 // 10100713
)

var qTimeStop = combat.StopMS(combat.FramesMS(155)) // 10100713

// 10100704 六轮按各自攻击键桥接计时，末轮可衔接 10100705。
var flurryFrames = [...]int{13, 36, 28, 28, 28, 62}

// 公测客户端 3217420 的基础成长面板和定弦 0 技能数据。技能表中 100 表示 100%。
var levels = map[int]combat.Stats{
	1:   {HP: 243, Attack: 50, Defense: 3, Overlimit: 8.232, CritRate: .05, CritDamage: 1.5},
	10:  {HP: 417, Attack: 86, Defense: 12, Overlimit: 20.58, CritRate: .05, CritDamage: 1.5},
	20:  {HP: 614, Attack: 126, Defense: 22, Overlimit: 34.3, CritRate: .05, CritDamage: 1.5},
	30:  {HP: 862, Attack: 177, Defense: 32, Overlimit: 48.02, CritRate: .05, CritDamage: 1.5},
	40:  {HP: 1111, Attack: 227, Defense: 42, Overlimit: 68.6, CritRate: .05, CritDamage: 1.5},
	50:  {HP: 1505, Attack: 308, Defense: 60, Overlimit: 96.04, CritRate: .05, CritDamage: 1.5},
	60:  {HP: 1898, Attack: 389, Defense: 81, Overlimit: 123.48, CritRate: .05, CritDamage: 1.5},
	70:  {HP: 2295, Attack: 469, Defense: 101, Overlimit: 150.92, CritRate: .05, CritDamage: 1.5},
	80:  {HP: 2739, Attack: 560, Defense: 121, Overlimit: 192.08, CritRate: .05, CritDamage: 1.5},
	90:  {HP: 3187, Attack: 651, Defense: 142, Overlimit: 233.24, CritRate: .05, CritDamage: 1.5},
	100: {HP: 3585, Attack: 731, Defense: 162, Overlimit: 274.4, CritRate: .05, CritDamage: 1.5},
}

var skills = map[string][]float64{
	"light":       progression.Percentages(367),
	"heavy":       progression.Percentages(60),
	"heavyFollow": progression.Percentages(170),
	"e":           progression.Percentages(165),
	"q":           progression.Percentages(750),
	"exit":        progression.Percentages(120),
	"light1":      progression.Percentages(16),
	"light2":      progression.Percentages(30),
	"light3":      progression.Percentages(30),
	"flurry1":     progression.Percentages(6),
	"flurry2":     progression.Percentages(25),
	"flurry3":     progression.Percentages(25),
	"flurry4":     progression.Percentages(25),
	"flurry5":     progression.Percentages(50),
	"flurry6":     progression.Percentages(160),
}

// CN_PC_3217420 hero 101007, numeric.ranks. Each row includes the five runes of
// that rank and the promotion bonuses from completed earlier ranks.
var ascensions = []combat.Ascension{
	0:  combat.NewAscension(0, 0, 0, 0, 0, 1, 1, 1, 1),
	1:  combat.NewAscension(5, 60, 8, 5, 0, 2, 1, 1, 2),
	2:  combat.NewAscension(5, 220, 32, 11, 26, 3, 2, 1, 2),
	3:  combat.NewAscension(5, 380, 56, 16, 51, 3, 3, 2, 3),
	4:  combat.NewAscension(5, 560, 80, 21, 89, 4, 3, 3, 4),
	5:  combat.NewAscension(5, 700, 96, 28, 154, 5, 4, 4, 4),
	6:  combat.NewAscension(5, 880, 112, 38, 199, 5, 5, 5, 5),
	7:  combat.NewAscension(5, 1080, 136, 44, 263, 7, 5, 7, 5),
	8:  combat.NewAscension(5, 1200, 160, 57, 321, 9, 7, 7, 5),
	9:  combat.NewAscension(5, 1480, 188, 71, 372, 9, 9, 7, 7),
	10: combat.NewAscension(5, 1760, 240, 86, 378, 9, 9, 9, 11),
	11: combat.NewAscension(5, 2080, 288, 102, 397, 11, 11, 9, 11),
	12: combat.NewAscension(5, 2420, 344, 119, 416, 11, 11, 11, 11),
}

// 第四段六轮的接触次数同时决定回能、削韧与四弦易伤。
var flurryHits = [...]int{2, 5, 5, 5, 5, 8}

func flurryResource(hits int) combat.Resource {
	n := float64(hits)
	return combat.Resource{EnergyGain: n * .2199, KiboEnergyGain: n * 0.85, ToughnessRatio: n * .0541, Hits: hits}
}

var favorabilityBonus = combat.FavorabilityBonus{HP: 110, Attack: 18}

var Definition = combat.Character{
	JointStrike: combat.JointStrikeHit{BasePercent: 40, EnergyGain: 1.6699, KiboEnergyGain: 6.5, AttackFrames: 50}, // 101007154

	Favorability: favorabilityBonus,
	Tunings: []combat.Tuning{
		{Name: "左来右往", Description: "芃芃施放普攻第四段时，自身韧性效果提升1级。芃芃获得普攻第四段的被动增益效果时，该增益效果层数翻倍。芃芃的星鸣技伤害倍率提高8%。"},
		{Name: "刚中带柔", Description: "芃芃施放强化星鸣技后，全队火属性与地属性伤害提高8%，持续24秒。"},
		{Name: "虚中藏实", Description: "攻击力提高40点，能量回复增幅提高4%。", Attack: 40, Bonuses: []combat.Buff{{EnergyRecharge: .04}}},
		{Name: "进退有度", Description: "芃芃普攻第四段每击命中敌方时，敌方受到的地属性伤害与火属性伤害提高2%，持续24秒，可叠加8层。"},
		{Name: "动静结合", Description: "防御力提高50点，生命值提高600点。", Defense: 50, HP: 600},
		{Name: "亦阴宜阳", Description: "芃芃的星决技最后一击命中敌方后，额外获得1枚地印记，并使自身攻击力提高15%，持续24秒。"},
	},
	Ascensions: ascensions,
	ID:         "pengpeng", Name: "芃芃", Role: "增幅", Element: "fire", Elements: []string{"fire", "earth"},
	Levels: levels, Skills: skills, BreakPower: 375,
	Resources: map[string]combat.Resource{
		// 10100701 首段自动衔接 10100702，分开结算 088 单击与 007/100 三击。
		"light1":      {EnergyGain: .73, KiboEnergyGain: 2.8599, ToughnessRatio: .1833},
		"light2":      {EnergyGain: 3 * .36, KiboEnergyGain: 3 * 1.3899, ToughnessRatio: 3 * .0888, Hits: 3},
		"light3":      {EnergyGain: 1.07, KiboEnergyGain: 4.1599, ToughnessRatio: .2666},
		"flurry1":     flurryResource(flurryHits[0]),
		"flurry2":     flurryResource(flurryHits[1]),
		"flurry3":     flurryResource(flurryHits[2]),
		"flurry4":     flurryResource(flurryHits[3]),
		"flurry5":     flurryResource(flurryHits[4]),
		"flurry6":     flurryResource(flurryHits[5]),
		"flurryHit":   flurryResource(1),
		"heavy":       {EnergyGain: 4 * .36, KiboEnergyGain: 4 * 1.3999, ToughnessRatio: 4 * .0895, Hits: 4},
		"heavyFollow": {EnergyGain: 5 * .5699, KiboEnergyGain: 5 * 2.24, ToughnessRatio: 5 * .1433, Hits: 5},
		// 下列三招按单击录入，在授予地印的节点切换削韧效率。
		"eHit":    {EnergyGain: .7599, KiboEnergyGain: 2.95, ToughnessRatio: .1888},
		"qHit":    {ToughnessRatio: .2981},
		"exitHit": {EnergyGain: .31, KiboEnergyGain: 1.2, ToughnessRatio: .077, Untagged: true}, // 101007101 仅 22、31。
	},
	New: func(b combat.Build) combat.Card {
		return &card{tuning: b.Tuning, levels: ascensions[b.Ascension].SkillLevels}
	},
}
