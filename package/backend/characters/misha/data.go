package misha

import (
	"maple/characters/progression"
	"maple/combat"
)

// 客户端 3217420 的基础成长面板和定弦 0 技能百分比。附加效果随所属动作的技能等级成长。
var levels = map[int]combat.Stats{
	1:   {HP: 269, Attack: 51, Defense: 3, Overlimit: 6.912, CritRate: 0.05, CritDamage: 1.5},
	10:  {HP: 462, Attack: 88, Defense: 12, Overlimit: 17.28, CritRate: 0.05, CritDamage: 1.5},
	20:  {HP: 681, Attack: 129, Defense: 22, Overlimit: 28.8, CritRate: 0.05, CritDamage: 1.5},
	30:  {HP: 956, Attack: 181, Defense: 33, Overlimit: 40.32, CritRate: 0.05, CritDamage: 1.5},
	40:  {HP: 1232, Attack: 232, Defense: 43, Overlimit: 57.6, CritRate: 0.05, CritDamage: 1.5},
	50:  {HP: 1668, Attack: 315, Defense: 62, Overlimit: 80.64, CritRate: 0.05, CritDamage: 1.5},
	60:  {HP: 2104, Attack: 397, Defense: 82, Overlimit: 103.68, CritRate: 0.05, CritDamage: 1.5},
	70:  {HP: 2544, Attack: 479, Defense: 103, Overlimit: 126.72, CritRate: 0.05, CritDamage: 1.5},
	80:  {HP: 3036, Attack: 572, Defense: 124, Overlimit: 161.28, CritRate: 0.05, CritDamage: 1.5},
	90:  {HP: 3533, Attack: 665, Defense: 144, Overlimit: 195.84, CritRate: 0.05, CritDamage: 1.5},
	100: {HP: 3975, Attack: 747, Defense: 165, Overlimit: 230.4, CritRate: 0.05, CritDamage: 1.5},
}

const seedHealFraction = .03

// 10700201–04 的技能衔接帧，末段取允许再次普攻的全技能打断。
var lightFrames = [...]int{14, 93, 87, 96}

const (
	heavyFrames     = 96  // 10700210/0，17340006214530000。
	fastHeavyFrames = 65  // 10700210/1，17750143746030000。
	eFrames         = 104 // 10700212，17359015591100000。末两击为脱手轨。
	qFrames         = 216 // 10700213，17198276618300001。
)

var qTimeStop = combat.StopMS(combat.FramesMS(101)) // 10700213

var skills = map[string][]float64{
	"light":  progression.Percentages(355),
	"heavy":  progression.Percentages(105),
	"thorns": progression.Percentages(10),
	"e":      progression.Percentages(360),
	"q":      progression.Percentages(625),
	"qBonus": {16, 16, 16, 16, 16, 16, 16, 16, 16, 16, 16, 16},
	"qHeal":  progression.Percentages(6),
	"exit":   progression.Percentages(2),
}

// 107002137×2、248×4、082×11、212×8+242。
var lightBase = [...]float64{10, 100, 110, 135}

// CN_PC_3217420 hero 107002, numeric.ranks. Each row includes the five runes of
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
	JointStrike: combat.JointStrikeHit{BasePercent: 40, EnergyGain: 2.8299, KiboEnergyGain: 11.05, AttackFrames: 85}, // 107002249

	Favorability: favorabilityBonus,
	Tunings: []combat.Tuning{
		{Name: "根脉于幽暗中积蓄", Description: "荆棘可叠2层。重击期间自身韧性提高1级。星决技伤害倍率提高12%。"},
		{Name: "枝叶于渴望中蔓延", Description: "普攻第四段、重击或精准防御反击使敌方受到的木、风伤害提高15%，持续24秒。星决技后可快速重击。"},
		{Name: "新芽于光芒中萌动", Description: "生命值+800，治疗加成+12%，能量回复增幅+5%。", HP: 800, Bonuses: []combat.Buff{{HealingBonus: .12, EnergyRecharge: .05}}},
		{Name: "树冠于风语中延展", Description: "星鸣技伤害倍率提高10%，星决技消耗印记后的全队木、风伤害增幅额外提高16%。"},
		{Name: "花朵于静谧中盛放", Description: "防御力+60，生命值+800，治疗加成+12%。", Defense: 60, HP: 800, Bonuses: []combat.Buff{{HealingBonus: .12}}},
		{Name: "果实于岁月中酝酿", Description: "星决技与星携技每次治疗使全队木、风伤害提高4%，至多6层，持续24秒。灵木之种每颗回复2点全队星决蓄能。"},
	},
	Ascensions: ascensions,
	ID:         "misha", Name: "米砂", Role: "赋予", Element: "wood", Elements: []string{"wood", "wind"},
	Levels: levels, Skills: skills, BreakPower: 375,
	// 公测 3217420，10700201–04、10、12、13。快速重击与普通重击同为 107002224 七击。
	Resources: map[string]combat.Resource{
		"light1": {EnergyGain: 2 * .17, KiboEnergyGain: 2 * 0.6499, ToughnessRatio: 2 * .0416, Hits: 2},
		"light2": {EnergyGain: 4 * .7799, KiboEnergyGain: 4 * 3.0199, ToughnessRatio: 4 * .1937, Hits: 4},
		"light3": {EnergyGain: 11 * .2599, KiboEnergyGain: 11 * 1.0299, ToughnessRatio: 11 * .0659, Hits: 11},
		"light4": {EnergyGain: 9 * .36, KiboEnergyGain: 9 * 1.3899, ToughnessRatio: 9 * .0888, Hits: 9},
		"heavy":  {EnergyGain: 3.22, KiboEnergyGain: 7 * 1.7799, ToughnessRatio: .7994, Hits: 7},
		// 浮茵 107002252 六发及各自子弹共十二击，另有 107002253 直击六次。
		"e":    {EnergyGain: 18 * .27, KiboEnergyGain: 18 * 1.0399, ToughnessRatio: 18 * .0666, Hits: 18},
		"q":    {ToughnessRatio: 1.8, Hits: 5},
		"exit": {},
	},
	New: func(b combat.Build) combat.Card {
		return &card{tuning: b.Tuning, levels: ascensions[b.Ascension].SkillLevels}
	},
}
