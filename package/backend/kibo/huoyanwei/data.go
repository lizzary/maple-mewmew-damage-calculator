package huoyanwei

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
	fireMarks          = 1
	kiboDefensePercent = 28
)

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

var jointStrike = combat.NewKiboJointStrike("火卫重击", 56,
	combat.KiboHit{Frame: 40, Percent: []float64{251.1, 351.6, 452, 552.5, 652.9}},
)

var counterFireDamagePercent = []float64{194.5, 233.4, 291.8, 350.1, 389}

var Definition = combat.NewKibo(combat.Gear{
	ID: "huoyanwei", Name: "火岩卫", Rarity: "5星",
	ActiveSkill: "爆岩护盾", CooldownMS: 24_000, JointStrike: jointStrike,
	KiboElement: "fire", CastDurationMS: combat.FramesMS(636),
	Signature: []combat.KiboHit{
		{Count: 3, Percent: []float64{97.3, 116.7, 145.9, 175.1, 194.5}, ToughnessRatio: 0.323},
		// 触碰屏障即可引爆。按单桩全中处理，场地物件只反击一次。
		{Name: "反击爆炸", Percent: counterFireDamagePercent, ToughnessRatio: 0.646},
	},
	OrdinarySkills: []combat.KiboSkillTiming{
		{Frames: 127, CooldownMS: 17_000, Priority: 3, GCDMS: 2_000, SelfGroup: 3, SelfMS: 13_000, PublicMS: 2_000}, // 501023
		{Frames: 115, CooldownMS: 10_000, Priority: 2, GCDMS: 2_000, SelfGroup: 2, SelfMS: 8_000, PublicMS: 2_000},  // 501005
	},
	InitialCandidates: initialCandidates, FlashCandidates: flashCandidates,
	Traits: []string{"岩甲"},
	Levels: combat.KiboLevels(combat.Stats{
		HP: 1.3335, Attack: 0.5387, Defense: 2.317, BreakPower: 1, Overlimit: 0.5499, CritRate: 0.1374, CritDamage: 1.5,
		EnergyPerSecond: 0.1124, AutoEnergyRecharge: 0.0003, AttackEnergyRecharge: 0.0003,
	}),
	SourceBonuses: []combat.Stats{
		2: {HPFlat: 1600, AttackFlat: 50, DefenseFlat: 42},
		3: {HPFlat: 3200, AttackFlat: 100, DefenseFlat: 84, BreakPower: 3, CritRate: 0.0455},
		4: {HPFlat: 6400, AttackFlat: 200, DefenseFlat: 168, BreakPower: 6, CritRate: 0.091},
		5: {HPFlat: 11200, AttackFlat: 350, DefenseFlat: 294, BreakPower: 9, CritRate: 0.1375},
		6: {HPFlat: 13500, AttackFlat: 450, DefenseFlat: 338, BreakPower: 25, CritRate: 0.3375},
	},
	Skills: map[string][]float64{
		"maxFireDamagePercent":     {291.9, 350.1, 437.7, 525.3, 583.5},
		"counterFireDamagePercent": counterFireDamagePercent,
		"fireMarks":                {fireMarks},
		"kiboDefensePercent":       {kiboDefensePercent},
	},
}, newCard)
