package lanyuxigeni

import (
	"maple/combat"
	"maple/kibo/factor/flash/chaofan"
	"maple/kibo/factor/flash/gancuililuo"
	"maple/kibo/factor/flash/lingqiaoconghui"
	"maple/kibo/factor/flash/quanneng"
	"maple/kibo/factor/flash/wukongburu"
	"maple/kibo/factor/flash/xinjirufen"
	"maple/kibo/factor/initial/liluo"
	"maple/kibo/factor/initial/wusi"
)

const (
	breakEfficiencyPercent     = 25
	durationMS                 = 16_000
	waterDamagePerStackPercent = 2.9
	maxWaterDamagePercentBonus = 29
)

var initialCandidates = []string{
	liluo.ID, // 利落
	wusi.ID,  // 无私
}

var flashCandidates = []string{
	gancuililuo.ID,     // 干脆利落
	wukongburu.ID,      // 无孔不入
	lingqiaoconghui.ID, // 灵巧聪慧
	quanneng.ID,        // 全能
	xinjirufen.ID,      // 心急如焚
	chaofan.ID,         // 超凡
}

var jointStrike = combat.NewKiboJointStrike("蓝羽断水", 56,
	combat.KiboHit{Frame: 40, Percent: []float64{251.1, 351.6, 452, 552.5, 652.9}},
)

var Definition = combat.NewKibo(combat.Gear{
	ID: "lanyuxigeni", Name: "蓝羽西格尼", Rarity: "5星",
	ActiveSkill: "羽舞旋击", CooldownMS: 24_000, JointStrike: jointStrike,
	KiboElement: "water", CastDurationMS: combat.FramesMS(230),
	Signature: []combat.KiboHit{
		{Count: 10, Percent: []float64{87.9, 105.4, 131.8, 158.1, 175.7}, ToughnessRatio: 0.081},
		{Count: 5, Percent: []float64{175.7, 210.9, 263.6, 316.3, 351.4}, ToughnessRatio: 0.162},
	},
	InitialCandidates: initialCandidates, FlashCandidates: flashCandidates,
	Traits: []string{"水花四溅"},
	Levels: combat.KiboLevels(combat.Stats{
		HP: 1.1444, Attack: 0.9102, Defense: 1.4679, BreakPower: 2, Overlimit: 0.5499, CritRate: 0.1731, CritDamage: 1.5,
		EnergyPerSecond: 0.1967, AutoEnergyRecharge: 0.0002, AttackEnergyRecharge: 0.0002,
	}),
	SourceBonuses: []combat.Stats{
		2: {HPFlat: 1600, AttackFlat: 50, DefenseFlat: 42},
		3: {HPFlat: 3200, AttackFlat: 100, DefenseFlat: 84, BreakPower: 3, CritRate: 0.0455},
		4: {HPFlat: 6400, AttackFlat: 200, DefenseFlat: 168, BreakPower: 6, CritRate: 0.091},
		5: {HPFlat: 11200, AttackFlat: 350, DefenseFlat: 294, BreakPower: 9, CritRate: 0.1375},
		6: {HPFlat: 13500, AttackFlat: 450, DefenseFlat: 338, BreakPower: 25, CritRate: 0.3375},
	},
	Skills: map[string][]float64{
		"breakEfficiencyPercent":     {breakEfficiencyPercent},
		"maxWaterDamagePercent":      {1757.5, 2108.5, 2636, 3162.5, 3514},
		"durationMs":                 {durationMS},
		"waterDamagePerStackPercent": {waterDamagePerStackPercent},
		"maxWaterDamagePercentBonus": {maxWaterDamagePercentBonus},
	},
}, newCard)
