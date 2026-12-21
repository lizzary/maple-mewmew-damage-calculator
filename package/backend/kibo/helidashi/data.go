package helidashi

import (
	"maple/combat"
	"maple/kibo/factor/flash/chaofan"
	"maple/kibo/factor/flash/gancuililuo"
	"maple/kibo/factor/flash/lingqiaoconghui"
	"maple/kibo/factor/flash/quanneng"
	"maple/kibo/factor/flash/wukongburu"
	"maple/kibo/factor/flash/xinjirufen"
	"maple/kibo/factor/initial/danshi"
	"maple/kibo/factor/initial/yonggan"
)

const (
	breakEfficiencyPercent    = 25
	durationMS                = 16_000
	kiboAttackPerStackPercent = 1
	kiboBreakPerStackPercent  = 3
	maxStacks                 = 5
)

var initialCandidates = []string{
	yonggan.ID, // 勇敢
	danshi.ID,  // 胆识
}

var flashCandidates = []string{
	gancuililuo.ID,     // 干脆利落
	wukongburu.ID,      // 无孔不入
	lingqiaoconghui.ID, // 灵巧聪慧
	quanneng.ID,        // 全能
	xinjirufen.ID,      // 心急如焚
	chaofan.ID,         // 超凡
}

var jointStrike = combat.NewKiboJointStrike("大师水流", 56,
	combat.KiboHit{Frame: 40, Percent: []float64{251.1, 351.6, 452, 552.5, 652.9}},
)

var Definition = combat.NewKibo(combat.Gear{
	ID: "helidashi", Name: "河狸大师", Rarity: "5星",
	ActiveSkill: "大师狸击", CooldownMS: 24_000, JointStrike: jointStrike,
	KiboElement: "water", CastDurationMS: combat.FramesMS(327),
	Signature: []combat.KiboHit{
		{Count: 2, Percent: []float64{263.6, 316.3, 395.4, 474.4, 527.1}, ToughnessRatio: 0.242},
		{Count: 3, Percent: []float64{175.7, 210.9, 263.6, 316.3, 351.4}, ToughnessRatio: 0.162},
		{Count: 3, Percent: []float64{234.3, 281.1, 351.4, 421.7, 468.6}, ToughnessRatio: 0.215},
	},
	InitialCandidates: initialCandidates, FlashCandidates: flashCandidates,
	Traits: []string{"驭水天赋"},
	Levels: combat.KiboLevels(combat.Stats{
		HP: 1.1444, Attack: 0.9102, Defense: 1.2843, BreakPower: 1.5, Overlimit: 0.5499, CritRate: 0.1731, CritDamage: 1.5,
		EnergyPerSecond: 0.1124, AutoEnergyRecharge: 0.0005, AttackEnergyRecharge: 0.0005,
	}),
	SourceBonuses: []combat.Stats{
		2: {HPFlat: 1600, AttackFlat: 50, DefenseFlat: 42},
		3: {HPFlat: 3200, AttackFlat: 100, DefenseFlat: 84, BreakPower: 3, CritRate: 0.0455},
		4: {HPFlat: 6400, AttackFlat: 200, DefenseFlat: 168, BreakPower: 6, CritRate: 0.091},
		5: {HPFlat: 11200, AttackFlat: 350, DefenseFlat: 294, BreakPower: 9, CritRate: 0.1375},
		6: {HPFlat: 13500, AttackFlat: 450, DefenseFlat: 338, BreakPower: 25, CritRate: 0.3375},
	},
	Skills: map[string][]float64{
		"breakEfficiencyPercent":    {breakEfficiencyPercent},
		"maxWaterDamagePercent":     {1757.2, 2108.6, 2635.8, 3162.8, 3514.2},
		"durationMs":                {durationMS},
		"kiboAttackPerStackPercent": {kiboAttackPerStackPercent},
		"kiboBreakPerStackPercent":  {kiboBreakPerStackPercent},
		"maxStacks":                 {maxStacks},
	},
}, newCard)
