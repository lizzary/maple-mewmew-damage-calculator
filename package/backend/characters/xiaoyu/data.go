package xiaoyu

import (
	"maple/characters/progression"
	"maple/combat"
)

// 10101001–05 的普攻衔接。结缘走 01/04/05 分轨 1（Skill0_8/9/10），
// 允许接续时同一动作可能仍有伤害轨未播放，整段仍在衔接点合并结算。
var lightFrames = [...]int{20, 35, 47, 30, 80}
var bondedLightFrames = [...]int{72, 75, 40}

const (
	heavyFrames         = 75  // 10101010 左右两轨
	bondedHeavyFrames   = 64  // 10101010 Skill2_End
	specialFrames       = 90  // 10101042 分轨 1，直接接普攻第三段
	bondedSpecialFrames = 60  // 10101042 分轨 2
	eFrames             = 120 // 10101012 普通形态第 86 帧仅可接重击
	bondedEFrames       = 86  // 101010129 结缘分轨允许普攻
	qFrames             = 295 // 10101013
	entryFrames         = 95  // 10101021
)

var (
	qTimeStop     = combat.StopMS(combat.FramesMS(134)) // 10101013
	entryTimeStop = combat.StopMS(combat.FramesMS(60))  // 10101021
)

// 国服 3217420 的逐击倍率按技能等级成长，保留未取整的总和。
var skills = map[string][]float64{
	"light":         progression.Percentages(358),
	"bondedLight":   progression.Percentages(380),
	"heavy":         progression.Percentages(145),
	"bondedHeavy":   progression.Percentages(135),
	"specialHeavy":  progression.Percentages(160),
	"bondedSpecial": progression.Percentages(216),
	"e":             progression.Percentages(300),
	"q":             progression.Percentages(760),
	"entry":         progression.Percentages(200),
}

// 普通 101010000/084/150/091/107/099，第三段弹体按十次接触。
// 结缘 124×6+134×3、125×2+126×2+127×8、128×5。
var lightBase = [...]float64{20, 50, 80, 80, 128}
var bondedLightBase = [...]float64{120, 160, 100}

func base(hp, attack, defense, overlimit float64) combat.Stats {
	return combat.Stats{HP: hp, Attack: attack, Defense: defense, CritRate: 0.05, CritDamage: 1.5, Overlimit: overlimit}
}

// CN_PC_3217420 hero 101010, numeric.ranks. Each row includes the five runes of
// that rank and the promotion bonuses from completed earlier ranks.
var ascensions = []combat.Ascension{
	0:  combat.NewAscension(0, 0, 0, 0, 0, 1, 1, 1, 1),
	1:  combat.NewAscension(5, 60, 20, 2, 0, 2, 1, 1, 2),
	2:  combat.NewAscension(5, 200, 48, 8, 26, 3, 2, 1, 2),
	3:  combat.NewAscension(5, 340, 68, 14, 58, 3, 3, 2, 3),
	4:  combat.NewAscension(5, 560, 80, 19, 103, 4, 3, 3, 4),
	5:  combat.NewAscension(5, 700, 92, 29, 155, 5, 4, 4, 4),
	6:  combat.NewAscension(5, 900, 108, 36, 213, 5, 5, 5, 5),
	7:  combat.NewAscension(5, 1020, 140, 44, 277, 7, 5, 7, 5),
	8:  combat.NewAscension(5, 1200, 164, 53, 341, 9, 5, 7, 7),
	9:  combat.NewAscension(5, 1440, 196, 68, 392, 9, 9, 7, 7),
	10: combat.NewAscension(5, 1720, 240, 83, 411, 9, 9, 9, 11),
	11: combat.NewAscension(5, 2020, 288, 97, 449, 11, 11, 9, 11),
	12: combat.NewAscension(5, 2380, 352, 112, 462, 11, 11, 11, 11),
}

var favorabilityBonus = combat.FavorabilityBonus{HP: 110, Attack: 18}

var Definition = combat.Character{
	JointStrike: combat.JointStrikeHit{BasePercent: 40, EnergyGain: 2, KiboEnergyGain: 7.8, AttackFrames: 60}, // 101010060

	Favorability: favorabilityBonus,
	Tunings: []combat.Tuning{
		{Name: "星河映双影", Description: "重击每击额外获得3点缘结值，结缘期间伤害提高20%。"},
		{Name: "心有千千结", Description: "星携技后获得满层玉未央和1枚风印记，玉未央每层攻击力增幅提升至12%。"},
		{Name: "芳菲惹红袖", Description: "超限强度+50，造成伤害+3%，风属性伤害+8%。", Overlimit: 50, Bonuses: []combat.Buff{{Damage: .03}, {Element: "wind", ElementalDamage: .08}}},
		{Name: "浮世梦中人", Description: "结缘期间每秒回复3点星决蓄能，星决技获得1枚光印记。"},
		{Name: "红线绕指长", Description: "超限强度+50，超限会心率+5%，光属性伤害+8%。", Overlimit: 50, Bonuses: []combat.Buff{{OverlimitCritRate: .05}, {Element: "light", ElementalDamage: .08}}},
		{Name: "千里寄相思", Description: "两种特殊重击至多消耗2枚风印记，消耗2枚返还1枚。超限命中后超限会心率+15%，持续15秒。结缘期间超限伤害+30%。"},
	},
	Ascensions: ascensions,
	ID:         "xiaoyu", Name: "涂山小玉", Role: "猛攻", Element: "wind", Elements: []string{"wind", "light"},
	Levels: map[int]combat.Stats{
		1: base(254, 54, 3, 13.992), 10: base(436, 94, 12, 34.98), 20: base(643, 138, 22, 58.3), 30: base(902, 192, 33, 81.62),
		40: base(1163, 247, 43, 116.6), 50: base(1574, 335, 62, 163.24), 60: base(1986, 422, 82, 209.88),
		70: base(2401, 510, 103, 256.52), 80: base(2866, 609, 124, 326.48), 90: base(3335, 707, 144, 396.44), 100: base(3752, 795, 165, 466.4),
	},
	Skills:     skills,
	BreakPower: 375,
	// 公测 3217420 的 10101001–05、10、12、13、21、42。用各伤害元素的
	// recoverSP 和 weakBreakDamageRate 逐击核算，结缘形态单独选表。
	Resources: map[string]combat.Resource{
		"light1": {EnergyGain: .67, KiboEnergyGain: 2.5999, ToughnessRatio: .1666},
		"light2": {EnergyGain: 4 * .2899, KiboEnergyGain: 4 * 1.1399, ToughnessRatio: 4 * .0729, Hits: 4},
		// 101010091 按接触计；固定木桩全中按一级剩余倍率 (358−20−50−80−128) / 8 推得 10 次。
		"light3":       {EnergyGain: 10 * .1599, KiboEnergyGain: 10 * 0.61, ToughnessRatio: 10 * .0391, Hits: 10},
		"light4":       {EnergyGain: 4 * .25, KiboEnergyGain: 4 * 0.98, ToughnessRatio: 4 * .0625, Hits: 4},
		"light5":       {EnergyGain: 8 * .15, KiboEnergyGain: 8 * 0.6, ToughnessRatio: 8 * .0385, Hits: 8},
		"bondedLight1": {EnergyGain: 9 * .27, KiboEnergyGain: 9 * 1.0399, ToughnessRatio: 9 * .0666, Hits: 9},
		"bondedLight2": {EnergyGain: 12 * .2099, KiboEnergyGain: 12 * 0.81, ToughnessRatio: 12 * .052, Hits: 12},
		"bondedLight3": {EnergyGain: 5 * .27, KiboEnergyGain: 5 * 1.0399, ToughnessRatio: 5 * .0666, Hits: 5},
		"heavy":        {EnergyGain: 7 * .36, KiboEnergyGain: 7 * 1.3899, ToughnessRatio: 7 * .0892, Hits: 7},
		"bondedHeavy":  {EnergyGain: 5 * .43, KiboEnergyGain: 5 * 1.6599, ToughnessRatio: 5 * .1066, Hits: 5},
		// 101010130/157 两段弹体按实际接触计，木桩用一级 160% / 每击 20% 折算。
		"specialHeavy":  {EnergyGain: 8 * .37, KiboEnergyGain: 8 * 1.45, ToughnessRatio: 8 * .0927, Hits: 8},
		"bondedSpecial": {EnergyGain: 12 * .17, KiboEnergyGain: 12 * 0.6499, ToughnessRatio: 12 * .0416, Hits: 12},
		"entry":         {EnergyGain: 8 * .4, KiboEnergyGain: 8 * 1.5399, ToughnessRatio: 8 * .0989, Hits: 8},
		"e":             {EnergyGain: 2.88, KiboEnergyGain: 8 * 1.3999, ToughnessRatio: .716, Hits: 8},
		"q":             {ToughnessRatio: 2.2908, Hits: 12},
	},
	New: func(b combat.Build) combat.Card {
		return &card{tuning: b.Tuning, levels: ascensions[b.Ascension].SkillLevels}
	},
}

const (
	bondKey          = "xiaoyu.bond"
	attackKey        = "xiaoyu.attack"
	bondDurationMS   = 10000
	attackDurationMS = 8000
	skillCooldownMS  = 16000
	entryCooldownMS  = 24000
	bondThreshold    = 100
	// One heavy input represents a complete attack. The project rotation
	// specifies the third input fills the gauge; model seven 5-point contacts.
	heavyGauge      = 35
	specialGauge    = 40
	bondMarks       = 2
	maxAttackStacks = 4
	attackPerStack  = 0.04
	bondedOverlimit = 0.25
)
