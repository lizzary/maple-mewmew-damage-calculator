package senjinglu

import (
	"maple/combat"
	"maple/kibo/factor/flash/chaofan"
	"maple/kibo/factor/flash/gancuililuo"
	"maple/kibo/factor/flash/lingqiaoconghui"
	"maple/kibo/factor/flash/xingyun"
	"maple/kibo/factor/flash/xinjirufen"
	"maple/kibo/factor/initial/kailang"
	"maple/kibo/factor/initial/kaixinguo"
	"maple/kibo/factor/initial/laladui"
)

const (
	baseAttackPercent        = 0.9
	hitCount                 = 2
	woodMarks                = 1
	bindDurationMS           = 5_000
	durationMS               = 8_000
	overlimitCritRatePercent = 7
	blessingDurationMS       = 20_000
)

var extraAttackCapPercent = []float64{4.5, 5.4, 6.8, 8.1, 9}

var extraAttackPer100AttackPercent = []float64{0.1385, 0.1731, 0.2269, 0.2769, 0.3115}

var initialCandidates = []string{
	kaixinguo.ID, // 开心果
	kailang.ID,   // 开朗
	laladui.ID,   // 啦啦队
}

var flashCandidates = []string{
	gancuililuo.ID,     // 干脆利落
	lingqiaoconghui.ID, // 灵巧聪慧
	xinjirufen.ID,      // 心急如焚
	xingyun.ID,         // 幸运
	chaofan.ID,         // 超凡
}

var jointStrike = combat.NewKiboJointStrike("森境顶角", 56,
	combat.KiboHit{Frame: 40, Percent: []float64{251.1, 351.6, 452, 552.5, 652.9}},
)

var woodDamagePerHitPercent = []float64{17.8, 21.4, 26.7, 32.1, 35.6}

var Definition = combat.NewKibo(combat.Gear{
	ID: "senjinglu", Name: "森境鹿", Rarity: "4星",
	ActiveSkill: "森境束缚", CooldownMS: 18_000, JointStrike: jointStrike,
	KiboElement: "wood", CastDurationMS: combat.FramesMS(95),
	Signature: []combat.KiboHit{
		{Count: hitCount, Percent: woodDamagePerHitPercent, ToughnessRatio: 0.606},
	},
	InitialCandidates: initialCandidates, FlashCandidates: flashCandidates,
	Traits: []string{"森林祝福"},
	Levels: combat.KiboLevels(combat.Stats{
		HP: 1.3357, Attack: 0.5735, Defense: 1.9831, BreakPower: 1, Overlimit: 0.5224, CritRate: 0.1668, CritDamage: 1.5,
		EnergyPerSecond: 0.1067, AutoEnergyRecharge: 0.0003, AttackEnergyRecharge: 0.0003,
	}),
	SourceBonuses: []combat.Stats{
		2: {HPFlat: 1600, AttackFlat: 50, DefenseFlat: 42},
		3: {HPFlat: 3200, AttackFlat: 100, DefenseFlat: 84, BreakPower: 3, CritRate: 0.0455},
		4: {HPFlat: 6400, AttackFlat: 200, DefenseFlat: 168, BreakPower: 6, CritRate: 0.091},
		5: {HPFlat: 11200, AttackFlat: 350, DefenseFlat: 294, BreakPower: 9, CritRate: 0.1375},
		6: {HPFlat: 13500, AttackFlat: 450, DefenseFlat: 338, BreakPower: 25, CritRate: 0.3375},
	},
	Skills: map[string][]float64{
		"woodDamagePerHitPercent":        woodDamagePerHitPercent,
		"baseAttackPercent":              {baseAttackPercent},
		"extraAttackPer100AttackPercent": extraAttackPer100AttackPercent,
		"extraAttackCapPercent":          extraAttackCapPercent,
		"hitCount":                       {hitCount},
		"woodMarks":                      {woodMarks},
		"bindDurationMs":                 {bindDurationMS},
		"durationMs":                     {durationMS},
		"overlimitCritRatePercent":       {overlimitCritRatePercent},
		"blessingDurationMs":             {blessingDurationMS},
	},
}, newCard)
