package maple

import (
	"maple/characters/progression"
	"maple/combat"
)

// 19900801–04 的基础普攻桥接。第二段取 17617311450400000，
// 第三段取六击轨 17562905657920000，排除静音攻击框。
var lightFrames = [...]int{28, 43, 36, 66}

const (
	heavyFrames      = 65  // 19900810
	eFrames          = 60  // 19900812 Skill3
	secondSpinFrames = 84  // 19900812 Skill3_1
	qFrames          = 179 // 19900813，后续法阵独立
)

var qTimeStop = combat.StopMS(combat.FramesMS(116)) // 19900813

const (
	heavyHits     = 5
	spinHits      = 7
	comboDuration = 10000
	spinWindow    = 10000
	skillCooldown = 24000
	exitCooldown  = 24000
	boostDuration = 24000
	fieldSeconds  = 10
	fieldLinger   = 10000
	trueRatio     = 0.02
	spinBoost     = 0.05
	fieldBoost    = 0.06
	passiveStep   = 0.06
	passiveCap    = 3
)

// 等级成长取自星原档案室 199008 的基础属性表，未叠加进阶节点。
var levels = map[int]combat.Stats{
	1:   {HP: 247, Attack: 50, Defense: 3, Overlimit: 8.4, CritRate: 0.05, CritDamage: 1.5},
	10:  {HP: 425, Attack: 86, Defense: 12, Overlimit: 21, CritRate: 0.05, CritDamage: 1.5},
	20:  {HP: 626, Attack: 126, Defense: 22, Overlimit: 35, CritRate: 0.05, CritDamage: 1.5},
	30:  {HP: 879, Attack: 176, Defense: 32, Overlimit: 49, CritRate: 0.05, CritDamage: 1.5},
	40:  {HP: 1133, Attack: 226, Defense: 42, Overlimit: 70, CritRate: 0.05, CritDamage: 1.5},
	50:  {HP: 1534, Attack: 306, Defense: 60, Overlimit: 98, CritRate: 0.05, CritDamage: 1.5},
	60:  {HP: 1935, Attack: 386, Defense: 81, Overlimit: 126, CritRate: 0.05, CritDamage: 1.5},
	70:  {HP: 2339, Attack: 466, Defense: 101, Overlimit: 154, CritRate: 0.05, CritDamage: 1.5},
	80:  {HP: 2792, Attack: 556, Defense: 121, Overlimit: 196, CritRate: 0.05, CritDamage: 1.5},
	90:  {HP: 3249, Attack: 646, Defense: 142, Overlimit: 238, CritRate: 0.05, CritDamage: 1.5},
	100: {HP: 3655, Attack: 726, Defense: 162, Overlimit: 280, CritRate: 0.05, CritDamage: 1.5},
}

// light 为四段合计，e 为二段旋风合计。BWIKI 的法阵倍率表随等级递增，
// 但公测客户端 3217420 的各级技能文本与原生伤害参数均为 20%，按后者取值。
var skills = map[string][]float64{
	"light":  progression.Percentages(186),
	"heavy":  progression.Percentages(30),
	"e":      progression.Percentages(245),
	"q":      progression.Percentages(280),
	"qField": {20, 20, 20, 20, 20, 20, 20, 20, 20, 20, 20, 20},
	"exit":   progression.Percentages(50),
}

// 199008000–006，第三段取基础形态的六次接触。
var lightBase = [...]float64{22, 36, 48, 80}

// CN_PC_3217420 hero 199008, numeric.ranks. Each row includes the five runes of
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

var favorabilityBonus = combat.FavorabilityBonus{HP: 110, Attack: 18}

var Definition = combat.Character{
	JointStrike: combat.JointStrikeHit{BasePercent: 40, EnergyGain: 1.33, KiboEnergyGain: 5.1999, AttackFrames: 65}, // 199008041

	Favorability: favorabilityBonus,
	Tunings: []combat.Tuning{
		{Name: "欢呼！旅程的起点", Description: "「喵喵连击」效果持续时间延长至24秒，且切换主控角色时可继承该效果。「喵喵连击」效果造成的真实伤害提高50%。"},
		{Name: "雀跃！梦幻的舞台", Description: "获得「喵喵连击」效果的角色攻击力提高，增幅为枫糖自身攻击力的8%。敌方受到「喵喵连击」效果造成的真实伤害时，额外受到1次枫糖自身攻击力250%的真实伤害，10秒内至多触发1次。"},
		{Name: "回旋！对决的丝带", Description: "攻击力提高40点，能量回复增幅提高4%。", Attack: 40, Bonuses: []combat.Buff{{EnergyRecharge: .04}}},
		{Name: "喵呜！尾尖的旋律", Description: "枫糖施放星携技命中敌方后，使敌方受到的光属性伤害提高8%，持续24秒。"},
		{Name: "闪耀！眸光的跳跃", Description: "防御力提高50点，生命值提高600点。", Defense: 50, HP: 600},
		{Name: "握紧！星星的连结", Description: "枫糖每次施放星鸣技后，全队超限强度提高6%，持续20秒，可叠加2层。"},
	},
	Ascensions: ascensions,
	ID:         "maple", Name: "枫糖", Role: "增幅", Element: "light", Elements: []string{"light", "wood"},
	Levels: levels, Skills: skills, BreakPower: 375,
	// 公测 3217420，19900801–04 基础普攻。第三段取四击蓄力和两击爆炸。
	Resources: map[string]combat.Resource{
		"light1": {EnergyGain: 4 * .23, KiboEnergyGain: 4 * 0.91, ToughnessRatio: 4 * .0583, Hits: 4},
		"light2": {EnergyGain: 6 * .23, KiboEnergyGain: 6 * 0.91, ToughnessRatio: 6 * .0583, Hits: 6},
		"light3": {EnergyGain: 6 * .18, KiboEnergyGain: 6 * 0.6899, ToughnessRatio: 6 * .0444, Hits: 6},
		"light4": {EnergyGain: 9 * .2399, KiboEnergyGain: 9 * 0.9499, ToughnessRatio: 9 * .0611, Hits: 9},
		// 199008007 重击按一级 30% / 6% 折算五次接触，199008030 旋风二段七击。
		// 重击和二段旋风逐击结算。连击 302/403 与二弦爆炸 412 的真伤均不削韧。
		"heavyHit": {EnergyGain: .43, KiboEnergyGain: 1.69, ToughnessRatio: .1083},
		"e":        {},
		"spinHit":  {EnergyGain: .7599, KiboEnergyGain: 2.97, ToughnessRatio: .1904},
		// 199008039/040 首次七击，199008038 留场法阵每秒一击，均带标签 303。
		"q":      {ToughnessRatio: 7 * .2261, Hits: 7},
		"qField": {ToughnessRatio: .1583, Action: combat.Q},
		// 199008029 连续弹体，固定木桩按一级 50% / 每击 5% 折算十次接触。
		"exit": {EnergyGain: 10 * .2, KiboEnergyGain: 10 * 0.7799, ToughnessRatio: 10 * .05, Hits: 10},
	},
	New: func(b combat.Build) combat.Card {
		return &card{tuning: b.Tuning, skillLevels: ascensions[b.Ascension].SkillLevels}
	},
}
