package maple

import "maple/combat"

const (
	lightStages   = 4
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
	"light":  {186, 205, 223, 242, 260, 279, 298, 316, 335, 353, 372, 391},
	"heavy":  {30, 33, 36, 39, 42, 45, 48, 51, 54, 57, 60, 63},
	"e":      {245, 270, 294, 319, 343, 368, 392, 417, 441, 466, 490, 515},
	"q":      {280, 308, 336, 364, 392, 420, 448, 476, 504, 532, 560, 588},
	"qField": {20, 20, 20, 20, 20, 20, 20, 20, 20, 20, 20, 20},
	"exit":   {50, 55, 60, 65, 70, 75, 80, 85, 90, 95, 100, 105},
}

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
	// 重击按单目标满命中折算为五次原生伤害。旋风二段有七个已确认的命中窗口。
	Resources: map[string]combat.Resource{
		"light": {EnergyGain: combat.Missing, ToughnessRatio: combat.Missing},
		"heavy": {EnergyGain: heavyHits * 0.43, ToughnessRatio: heavyHits * 0.1083},
		"e":     {EnergyGain: 0, ToughnessRatio: 0},
		"e2":    {EnergyGain: 7 * 0.7599, ToughnessRatio: 7 * 0.1904},
		"q":     {EnergyGain: 0, ToughnessRatio: combat.Missing},
		"exit":  {EnergyGain: combat.Missing, ToughnessRatio: combat.Missing},
	},
	New: func(b combat.Build) combat.Card {
		return &card{tuning: b.Tuning, skillLevels: ascensions[b.Ascension].SkillLevels}
	},
}
