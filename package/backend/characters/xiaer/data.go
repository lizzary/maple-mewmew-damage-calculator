package xiaer

import (
	"maple/characters/progression"
	"maple/combat"
)

// 公测 3217420：hero-loadout 的基础面板，角色 109002 的各级技能与命中资源表。
var levels = map[int]combat.Stats{
	1:   {HP: 259, Attack: 59, Defense: 3, Overlimit: 5.7, CritRate: 0.05, CritDamage: 1.5},
	10:  {HP: 444, Attack: 102, Defense: 12, Overlimit: 14.25, CritRate: 0.05, CritDamage: 1.5},
	20:  {HP: 655, Attack: 149, Defense: 23, Overlimit: 23.75, CritRate: 0.05, CritDamage: 1.5},
	30:  {HP: 919, Attack: 209, Defense: 34, Overlimit: 33.25, CritRate: 0.05, CritDamage: 1.5},
	40:  {HP: 1184, Attack: 268, Defense: 45, Overlimit: 47.5, CritRate: 0.05, CritDamage: 1.5},
	50:  {HP: 1604, Attack: 363, Defense: 64, Overlimit: 66.5, CritRate: 0.05, CritDamage: 1.5},
	60:  {HP: 2023, Attack: 458, Defense: 86, Overlimit: 85.5, CritRate: 0.05, CritDamage: 1.5},
	70:  {HP: 2445, Attack: 553, Defense: 107, Overlimit: 104.5, CritRate: 0.05, CritDamage: 1.5},
	80:  {HP: 2919, Attack: 660, Defense: 129, Overlimit: 133, CritRate: 0.05, CritDamage: 1.5},
	90:  {HP: 3397, Attack: 767, Defense: 151, Overlimit: 161.5, CritRate: 0.05, CritDamage: 1.5},
	100: {HP: 3821, Attack: 862, Defense: 172, Overlimit: 190, CritRate: 0.05, CritDamage: 1.5},
}

// 10900201–05 的普攻衔接帧。第二、三次输入用 17295133743490000 和
// 17308910479120000，后者含 099 的三次攻击框。
var lightFrames = [...]int{20, 21, 44, 42, 55, 58}

const (
	// 10900210 在第 90 帧由 393、383、415 跳到 10900241/0、1、2。
	chargeFrames     = 90
	heavyFrames      = chargeFrames + 23  // 17198286803870001。
	spearFrames      = chargeFrames + 103 // 17240513358270000。
	spearComboFrames = chargeFrames + 148 // 17739871115850000，含一弦连击。
	eFrames          = 86                 // 10900212。
	qFrames          = 228                // 10900213。
	entryFrames      = 154                // 10900221。
	light5StartFrame = 8                  // 踏波和投枪的普攻桥接从 10900204 第 8 帧进入。
)

var (
	qTimeStop     = combat.StopMS(combat.FramesMS(126)) // 10900213
	entryTimeStop = combat.StopMS(combat.FramesMS(51))  // 10900221
)

var skills = map[string][]float64{
	// 10900201–05 中 10900202 拆成两次输入，与资源表共用段号。
	"light":  progression.Percentages(441),
	"light1": progression.Percentages(15 + 10),
	"light2": progression.Percentages(2 * 12),
	"light3": progression.Percentages(3 * 14),
	"light4": progression.Percentages(30 + 60),
	"light5": progression.Percentages(5 * 25),
	"light6": progression.Percentages(9 * 15),
	"heavy":  progression.Percentages(50),
	// 10900241 六击合计：109002136 + 4 × 109002339，第三击按无双印、双印、双印且星鸣/星决后 8 秒内
	// 分别取 109002377、109002394、109002439。一级对应 70% + 4 × 20% + (200% / 300% / 500%)。
	"spear":         progression.Percentages(70 + 4*20 + 200),
	"spearMarked":   progression.Percentages(70 + 4*20 + 300),
	"spearEnhanced": progression.Percentages(70 + 4*20 + 500),
	"combo":         progression.Percentages(4*30 + 80),
	"e":             progression.Percentages(10*40 + 60),
	// 恒世之枪全中：109002151 × 4、109002056 × 6、109002371 × 1。二级起与展示总值不同。
	"q":     progression.Percentages(4*100 + 6*140 + 300),
	"entry": progression.Percentages(50 + 4*35 + 70),
}

// CN_PC_3217420 hero 109002, numeric.ranks. Each row includes the five runes of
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
	JointStrike: combat.JointStrikeHit{BasePercent: 40, EnergyGain: 1.8999, KiboEnergyGain: 7.4099, AttackFrames: 55, Element: "light"}, // 109002176

	Favorability: favorabilityBonus,
	Tunings: []combat.Tuning{
		{Name: "立于誓言之下", Description: "重击第二型末段追加一次连击（1级200%攻击力）。重击暴击率提高10%。", Bonuses: []combat.Buff{{Action: combat.Heavy, CritRate: .10}}},
		{Name: "佩戴忠诚之冠", Description: "获得勇毅时光属性伤害增幅提高10%，持续15秒。重击第二型伤害倍率提高15%。"},
		{Name: "直面恐惧之锋", Description: "攻击力+50，暴击率+4%，光属性伤害+8%。", Attack: 50, Bonuses: []combat.Buff{{CritRate: .04}, {Element: "light", ElementalDamage: .08}}},
		{Name: "克制自身之欲", Description: "重击第二型恢复3点星决蓄能并减少1秒星鸣技冷却，10秒内至多触发1次。重击伤害提高10%。", Bonuses: []combat.Buff{{HeavyDamage: .10}}},
		{Name: "守护弱者之责", Description: "攻击力+50，暴击伤害+8%，受到伤害-5%。", Attack: 50, Bonuses: []combat.Buff{{CritDamage: .08, Reduction: .05}}},
		{Name: "加冕荣耀之名", Description: "造成伤害提高20%，对架势被破坏的敌方额外提高20%。", Bonuses: []combat.Buff{{Damage: .20, BrokenDamage: .20}}},
	},
	Ascensions: ascensions,
	ID:         "xiaer", Name: "夏儿", Role: "爆发", Element: "water", Elements: []string{"water", "light"},
	Levels: levels, Skills: skills, BreakPower: 560,
	Resources: map[string]combat.Resource{
		// 3217420 流水贯石的六段普攻。10900202 的两次 12% 和三次 14% 续接各占一次输入。
		"light1": {EnergyGain: 2 * .33, KiboEnergyGain: 2 * 1.2999, ToughnessRatio: 2 * .0833, Hits: 2},
		"light2": {EnergyGain: 2 * .4199, KiboEnergyGain: 2 * 1.6399, ToughnessRatio: 2 * .105, Hits: 2},
		"light3": {EnergyGain: 3 * .4199, KiboEnergyGain: 3 * 1.6399, ToughnessRatio: 3 * .105, Hits: 3},
		"light4": {EnergyGain: 2 * .6999, KiboEnergyGain: 2 * 2.73, ToughnessRatio: 2 * .175, Hits: 2},
		"light5": {EnergyGain: 5 * .37, KiboEnergyGain: 5 * 1.4299, ToughnessRatio: 5 * .0916, Hits: 5},
		"light6": {EnergyGain: 9 * .2099, KiboEnergyGain: 9 * 0.8399, ToughnessRatio: 9 * .0537, Hits: 9},
		// 重击的突刺、收尾各 5 击。投枪三档均为 6 击，另计一弦连击。
		"heavy": {EnergyGain: 10 * .61, KiboEnergyGain: 10 * 2.3699, ToughnessRatio: 10 * .1516, Hits: 10, Element: "light"},
		"spear": {EnergyGain: 6 * .6899, KiboEnergyGain: 6 * 2.68, ToughnessRatio: 6 * .1716, Hits: 6, Element: "light"},
		"combo": {EnergyGain: 5 * .31, KiboEnergyGain: 5 * 1.22, ToughnessRatio: 5 * .0783, Hits: 5, Element: "light"},
		"e":     {EnergyGain: 11 * .2599, KiboEnergyGain: 11 * 1.0199, ToughnessRatio: 11 * .0651, Hits: 11, Element: "light"},
		"q":     {ToughnessRatio: 11 * .1727, Hits: 11, Element: "light"},
		"entry": {EnergyGain: 6 * .86, KiboEnergyGain: 6 * 3.3399, ToughnessRatio: 6 * .2138, Hits: 6, Element: "light"},
	},
	New: func(b combat.Build) combat.Card {
		return &card{tuning: b.Tuning, skillLevels: ascensions[b.Ascension].SkillLevels}
	},
}
