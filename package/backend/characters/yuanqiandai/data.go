package yuanqiandai

import (
	"maple/characters/progression"
	"maple/combat"
)

// 10400110 普通和快速满蓄取首个可接普攻的分轨窗口。
// 取可输入帧，脱手攻击仍与本次动作合并结算。
const (
	heavyFrames      = 186 // 17199186087430001
	quickHeavyFrames = 126 // 17232736964440000
	eFrames          = 79  // 10400112 主轨
	qFrames          = 294 // 10400113 主轨 17792681264810000
	entryFrames      = 141 // 10400121
)

// 10400113 主轨有两段时停，中间 51 帧正常走表。
var qTimeStop = combat.TimeStop{
	{0, combat.FramesMS(95)},
	{combat.FramesMS(146), combat.FramesMS(203)},
}

var entryTimeStop = combat.StopMS(combat.FramesMS(60)) // 10400121

// 公测 3217420，template_hero.type=1 的各档基值乘 template_value[104001]。
// 生命、攻击、防御按角色详情口径向下取整，超限强度保留小数。满好感单独装配。
var levels = map[int]combat.Stats{
	1:   {HP: 257, Attack: 60, Defense: 3, Overlimit: 6.48, CritRate: .05, CritDamage: 1.5},
	10:  {HP: 441, Attack: 104, Defense: 12, Overlimit: 16.2, CritRate: .05, CritDamage: 1.5},
	20:  {HP: 650, Attack: 153, Defense: 22, Overlimit: 27, CritRate: .05, CritDamage: 1.5},
	30:  {HP: 912, Attack: 213, Defense: 33, Overlimit: 37.8, CritRate: .05, CritDamage: 1.5},
	40:  {HP: 1176, Attack: 274, Defense: 43, Overlimit: 54, CritRate: .05, CritDamage: 1.5},
	50:  {HP: 1592, Attack: 371, Defense: 62, Overlimit: 75.6, CritRate: .05, CritDamage: 1.5},
	60:  {HP: 2008, Attack: 469, Defense: 82, Overlimit: 97.2, CritRate: .05, CritDamage: 1.5},
	70:  {HP: 2428, Attack: 566, Defense: 103, Overlimit: 118.8, CritRate: .05, CritDamage: 1.5},
	80:  {HP: 2898, Attack: 675, Defense: 124, Overlimit: 151.2, CritRate: .05, CritDamage: 1.5},
	90:  {HP: 3372, Attack: 785, Defense: 144, Overlimit: 183.6, CritRate: .05, CritDamage: 1.5},
	100: {HP: 3794, Attack: 882, Defense: 165, Overlimit: 216, CritRate: .05, CritDamage: 1.5},
}

var favorabilityBonus = combat.FavorabilityBonus{HP: 110, Attack: 18}

// talent_rank 85–96 与 talent_rune，累计本阶五个星赐和此前各阶突破奖励。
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

// 10400101–05 的原生子技能。每行一次输入，hits 是一级本体逐击百分数。
// spendAt 是 104001641 扣业火前已打出的本体击数，ghostHits 是一次协同的命中数。
type lightStep struct {
	suffix, label      string
	hits               []int
	spendAt, ghostHits int
	frames             int // 该次输入至可接下一次普攻
}

var lightSteps = [...]lightStep{
	{"1", "1", []int{20}, 0, 0, 15},
	{"2", "2", []int{15, 15, 20}, 0, 0, 41},
	{"3a", "3·第1轮", []int{15, 20, 20}, 1, 1, 32},
	{"3b", "3·第2轮", []int{25, 25, 25}, 2, 1, 28},
	{"3c", "3·第3轮", []int{25, 25}, 1, 1, 20},
	{"3d", "3·第4轮", []int{25, 25, 25, 25, 25}, 1, 3, 37},
	{"4", "4", []int{12, 12, 12, 12, 12, 12, 12, 12}, 0, 3, 49},
	{"5", "5", []int{20, 20, 20, 20, 20, 20}, 2, 3, 85},
}

func skillTable() map[string][]float64 {
	table := map[string][]float64{
		"lightGhost":         progression.Percentages(90),
		"lightGhostEnhanced": progression.Percentages(135),
		"heavy":              progression.Percentages(45 + 2*20 + 6*30),
		"e":                  progression.Percentages(70 + 6*50),
		"q":                  progression.Percentages(5*100 + 200 + 500),
		"entry":              progression.Percentages(20 + 8*10),
	}
	total := 0
	for _, step := range lightSteps {
		sum := 0
		for _, hit := range step.hits {
			sum += hit
		}
		table["light"+step.suffix] = progression.Percentages(float64(sum))
		total += sum
	}
	table["light"] = progression.Percentages(float64(total))
	return table
}

var skills = skillTable()

var Definition = combat.Character{
	JointStrike: combat.JointStrikeHit{BasePercent: 40, EnergyGain: 1.6699, KiboEnergyGain: 6.5, AttackFrames: 50}, // 104001172

	ID: "yuanqiandai", Name: "源千代", Role: "爆发", Element: "dark", Elements: []string{"dark"},
	Levels: levels, Skills: skills, BreakPower: 560, Ascensions: ascensions, Favorability: favorabilityBonus,
	// 定弦名称与说明取先遣服 33602849 的 hero_grade 163–168，触发条件对照战斗元素。
	Tunings: []combat.Tuning{
		{Name: "第一步：下定决心", Description: "星携技命中额外获得1层业火。每获得1层业火，暴击率提高5%，持续15秒，最多6层。星鸣技命中后可从普攻第三段起手。"},
		{Name: "第二步：踏上旅途", Description: "满蓄重击额外获得1枚暗印记和1层业火，命中后可从普攻第三段起手。第五段鬼手命中后获得2层业火。重击伤害倍率提高100%。"},
		{Name: "第三步：适应孤独", Description: "攻击力+50，暴击伤害+8%，暗属性伤害增幅+8%。", Attack: 50, Bonuses: []combat.Buff{{CritDamage: .08}, {Element: "dark", ElementalDamage: .08}}},
		{Name: "第四步：吵闹相遇", Description: "每消耗1层业火，暗属性伤害提高8%，持续15秒，最多6层。"},
		{Name: "第五步：脚步纷乱", Description: "攻击力+50，暴击伤害+8%，防御穿透+4%。", Attack: 50, Bonuses: []combat.Buff{{CritDamage: .08, DefensePenetration: .04}}},
		{Name: "第六步：相伴而行", Description: "星决技后可从普攻第三段起手，首次耗尽业火时立即补满6层。普攻第三、四、五段伤害倍率提高100%。"},
	},
	Resources: map[string]combat.Resource{
		// 10400101–05 的本体和鬼手（586–592、608–615 等）均带 300 标签。
		// 连击、协同逐击调用，表内为单次 recoverSP 与 weakBreakDamageRate，鬼手不回能。
		"light1":       {EnergyGain: .67, KiboEnergyGain: 2.5999, ToughnessRatio: .1666},
		"light2":       {EnergyGain: .4199, KiboEnergyGain: 1.6499, ToughnessRatio: .1055},
		"light3a":      {EnergyGain: .31, KiboEnergyGain: 1.21, ToughnessRatio: .0777},
		"light3b":      {EnergyGain: .31, KiboEnergyGain: 1.21, ToughnessRatio: .0777},
		"light3c":      {EnergyGain: .33, KiboEnergyGain: 1.2999, ToughnessRatio: .0833},
		"light3d":      {EnergyGain: .25, KiboEnergyGain: 0.9599, ToughnessRatio: .0616},
		"light4":       {EnergyGain: .20, KiboEnergyGain: 0.8, ToughnessRatio: .051},
		"light5":       {EnergyGain: .46, KiboEnergyGain: 1.7999, ToughnessRatio: .1152},
		"lightGhost3a": {ToughnessRatio: .2916},
		"lightGhost3b": {ToughnessRatio: .30},
		"lightGhost3c": {ToughnessRatio: .2083},
		"lightGhost3d": {ToughnessRatio: .1194},
		"lightGhost4":  {ToughnessRatio: .1361},
		"lightGhost5":  {ToughnessRatio: .2555},
		"heavy":        {EnergyGain: 9 * .6899, KiboEnergyGain: 9 * 2.7, ToughnessRatio: 9 * .1731, Hits: 9},
		"e":            {EnergyGain: 7 * .3799, KiboEnergyGain: 7 * 1.49, ToughnessRatio: 7 * .0952, Hits: 7},
		"q":            {ToughnessRatio: 7 * .3702, Hits: 7},
		"entry":        {EnergyGain: 9 * .4699, KiboEnergyGain: 9 * 1.85, ToughnessRatio: 9 * .1185, Hits: 9},
	},
	New: func(b combat.Build) combat.Card {
		return &card{tuning: b.Tuning, levels: ascensions[b.Ascension].SkillLevels}
	},
}
