package falanta

import (
	"maple/characters/progression"
	"maple/combat"
)

var lightStageRatio = [...]float64{48, 50, 60, 105}

// 11100101–04 连续轻击按能接 11100105 的时点计。提前 3 帧会走普通连段。
var lightFrames = [...]int{24, 45, 52, 47}

// 11100105/0–2 的目押窗口和一弦「普攻必追击」窗口。
var chaseFrames = [...]int{34, 74, 63}
var guaranteedChaseFrames = [...]int{31, 71, 63}

// E 命中后的 111001500 将追击改为 11100105/3–5。
var eChaseFrames = [...]int{31, 73, 63}

const (
	heavyFrames = 80  // 11100110，六击所在 17302707505620000。
	eFrames     = 100 // 11100112，17575749674060000。
	qFrames     = 240 // 11100113，17199180309990001。
	entryFrames = 136 // 11100121，133 帧过早，136 帧接追击。
)

var (
	qTimeStop     = combat.StopMS(combat.FramesMS(146)) // 11100113
	entryTimeStop = combat.StopMS(combat.FramesMS(59))  // 11100121
)

// 公测 3217420：hero-loadout 的基础面板，角色 111001 的各级技能与命中资源表。
var levels = map[int]combat.Stats{
	1:   {HP: 256, Attack: 54, Defense: 3, Overlimit: 5.82, CritRate: 0.05, CritDamage: 1.5},
	10:  {HP: 439, Attack: 93, Defense: 12, Overlimit: 14.55, CritRate: 0.05, CritDamage: 1.5},
	20:  {HP: 647, Attack: 137, Defense: 23, Overlimit: 24.25, CritRate: 0.05, CritDamage: 1.5},
	30:  {HP: 909, Attack: 191, Defense: 33, Overlimit: 33.95, CritRate: 0.05, CritDamage: 1.5},
	40:  {HP: 1171, Attack: 245, Defense: 44, Overlimit: 48.5, CritRate: 0.05, CritDamage: 1.5},
	50:  {HP: 1586, Attack: 332, Defense: 63, Overlimit: 67.9, CritRate: 0.05, CritDamage: 1.5},
	60:  {HP: 2001, Attack: 419, Defense: 84, Overlimit: 87.3, CritRate: 0.05, CritDamage: 1.5},
	70:  {HP: 2419, Attack: 506, Defense: 105, Overlimit: 106.7, CritRate: 0.05, CritDamage: 1.5},
	80:  {HP: 2887, Attack: 604, Defense: 126, Overlimit: 135.8, CritRate: 0.05, CritDamage: 1.5},
	90:  {HP: 3360, Attack: 702, Defense: 147, Overlimit: 164.9, CritRate: 0.05, CritDamage: 1.5},
	100: {HP: 3780, Attack: 789, Defense: 168, Overlimit: 194, CritRate: 0.05, CritDamage: 1.5},
}

var skills = map[string][]float64{
	"light":  progression.Percentages(263),
	"chase1": progression.Percentages(105),
	"chase2": progression.Percentages(150),
	"chase3": progression.Percentages(180),
	"heavy":  progression.Percentages(100),
	"e":      progression.Percentages(225),
	"q":      progression.Percentages(1110),
	// 111001577：成功消耗两枚同色印记后获得的架势破坏效率。
	"qBreakEfficiency": progression.Percentages(20),
	"entry":            progression.Percentages(185),
}

// CN_PC_3217420 hero 111001, numeric.ranks. Each row includes the five runes of
// that rank and the promotion bonuses from completed earlier ranks.
var ascensions = []combat.Ascension{
	0:  combat.NewAscension(0, 0, 0, 0, 0, 1, 1, 1, 1),
	1:  combat.NewAscension(5, 60, 20, 2, 0, 2, 1, 1, 2),
	2:  combat.NewAscension(5, 200, 64, 8, 0, 3, 2, 1, 2),
	3:  combat.NewAscension(5, 360, 104, 13, 0, 3, 3, 2, 3),
	4:  combat.NewAscension(5, 540, 144, 20, 0, 4, 3, 3, 4),
	5:  combat.NewAscension(5, 700, 188, 29, 0, 5, 4, 4, 4),
	6:  combat.NewAscension(5, 920, 240, 35, 0, 5, 5, 5, 5),
	7:  combat.NewAscension(5, 1060, 300, 45, 0, 7, 5, 7, 5),
	8:  combat.NewAscension(5, 1280, 360, 53, 0, 9, 5, 7, 7),
	9:  combat.NewAscension(5, 1520, 420, 69, 0, 9, 9, 7, 7),
	10: combat.NewAscension(5, 1820, 468, 85, 0, 11, 9, 9, 9),
	11: combat.NewAscension(5, 2100, 536, 101, 0, 11, 11, 9, 11),
	12: combat.NewAscension(5, 2460, 604, 117, 0, 11, 11, 11, 11),
}

var favorabilityBonus = combat.FavorabilityBonus{HP: 110, Attack: 18}

var Definition = combat.Character{
	JointStrike: combat.JointStrikeHit{BasePercent: 900, EnergyGain: 2, KiboEnergyGain: 7.8, AttackFrames: 50}, // 111001214

	Favorability: favorabilityBonus,
	Tunings: []combat.Tuning{
		{Name: "风起，羽翼展开", Description: "星鸣技或星决技后20秒内必定触发追击，至多6次。追击伤害倍率提高20%。"},
		{Name: "孤鹰穿越峡谷", Description: "追击命中获得自身生命值10%的护盾，10秒内至多触发1次，重复获取刷新护盾值。持盾期间架势破坏效率提高20%。"},
		{Name: "于夜色中沉思", Description: "攻击力+50，破韧值+50，架势破坏效率+8%。", Attack: 50, BreakPower: 50, Bonuses: []combat.Buff{{BreakEfficiency: .08}}},
		{Name: "锋刃被风雕琢", Description: "星决技命中后使敌方受到伤害提高15%，持续24秒。"},
		{Name: "沉默的誓言", Description: "攻击力+50，防御穿透+4%，风属性伤害+8%。", Attack: 50, Bonuses: []combat.Buff{{DefensePenetration: .04}, {Element: "wind", ElementalDamage: .08}}},
		{Name: "霍克加尔的决心", Description: "超限命中使敌方受到的对应属性伤害提高4%，持续20秒，至多5层，每层独立计时。"},
	},
	Ascensions: ascensions,
	ID:         "falanta", Name: "法兰塔", Role: "破坏", Element: "wind", Elements: []string{"wind", "thunder"},
	Levels: levels, Skills: skills, BreakPower: 770,
	Resources: map[string]combat.Resource{
		// 3217420 疾风投羽的四段本体，追击另走 11100105 的三条子技能。
		"light1":     {EnergyGain: 2 * .3499, KiboEnergyGain: 2 * 1.37, ToughnessRatio: 2 * .0875, Hits: 2},
		"light2":     {EnergyGain: 6 * .23, KiboEnergyGain: 6 * 0.91, ToughnessRatio: 6 * .0583, Hits: 6},
		"light3":     {EnergyGain: 5 * .33, KiboEnergyGain: 5 * 1.2699, ToughnessRatio: 5 * .0816, Hits: 5},
		"light4":     {EnergyGain: 5 * .2899, KiboEnergyGain: 5 * 1.1399, ToughnessRatio: 5 * .0733, Hits: 5},
		"chase1":     {EnergyGain: .23, KiboEnergyGain: 0.8799, ToughnessRatio: .0566},
		"chase1Tail": {EnergyGain: 4 * .23, KiboEnergyGain: 4 * 0.8799, ToughnessRatio: 4 * .0566, Hits: 4},
		// 追击二段：221×3、502、280×7。第四击有印记改用 503。
		"chase2":      {EnergyGain: .2199, KiboEnergyGain: 0.87, ToughnessRatio: .056},
		"chase2Break": {EnergyGain: .2199, KiboEnergyGain: 0.87, ToughnessRatio: .4835},
		"chase2Tail":  {EnergyGain: 7 * .2199, KiboEnergyGain: 7 * 0.87, ToughnessRatio: 7 * .056, Hits: 7},
		// Wiki 标注了三段首击 505→506。原生 17719172559860000 第 29 帧
		// 另查 337，触发 burst 的轨道在 32/39/45 帧以 250 替换 222。
		"chase3":          {EnergyGain: .5299, KiboEnergyGain: 2.0499, ToughnessRatio: .1312},
		"chase3Break":     {EnergyGain: .5299, KiboEnergyGain: 2.0499, ToughnessRatio: .2595},
		"chase3Tail":      {EnergyGain: 3 * .5299, KiboEnergyGain: 3 * 2.0499, ToughnessRatio: 3 * .1312, Hits: 3},
		"chase3BreakTail": {EnergyGain: 3 * .5299, KiboEnergyGain: 3 * 2.0499, ToughnessRatio: 3 * .2595, Hits: 3},
		"heavy":           {EnergyGain: 6 * .4399, KiboEnergyGain: 6 * 1.73, ToughnessRatio: 6 * .1111, Hits: 6},
		"e":               {EnergyGain: 6 * .56, KiboEnergyGain: 6 * 2.17, ToughnessRatio: 6 * .1388, Hits: 6},
		// 11100113 第五击 333 → 334。
		"q":           {ToughnessRatio: 4 * .25, Hits: 4},
		"qFifth":      {ToughnessRatio: .25},
		"qFifthBreak": {ToughnessRatio: 1.7321},
		"qTail":       {ToughnessRatio: 3 * .25, Hits: 3},
		// 111001041 为不带 315 标签的入场子弹，其余六击 327–329 带 315 标签。
		"entryArrow": {EnergyGain: .6299, KiboEnergyGain: 2.47, ToughnessRatio: .1583, Untagged: true},
		"entry":      {EnergyGain: 6 * .6299, KiboEnergyGain: 6 * 2.47, ToughnessRatio: 6 * .1583, Hits: 6},
	},
	New: func(b combat.Build) combat.Card {
		return &card{tuning: b.Tuning, skillLevels: ascensions[b.Ascension].SkillLevels}
	},
}
