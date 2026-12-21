package yanzhuojiaoyang

import (
	"maple/combat"
	"maple/kibo/factor/flash/chaofan"
	"maple/kibo/factor/flash/dalishi"
	"maple/kibo/factor/flash/quanneng"
	"maple/kibo/factor/flash/tufaqixiang"
	"maple/kibo/factor/flash/wukongburu"
	"maple/kibo/factor/flash/xingyun"
	"maple/kibo/factor/initial/lingli"
	"maple/kibo/factor/initial/yukuai"
)

const (
	hornPercent          = 14
	kiboOverlimitPercent = 4.5
	fireMarksConsumed    = 1
	durationMS           = 16_000
)

var initialCandidates = []string{
	lingli.ID, // 凌厉
	yukuai.ID, // 愉快
}

var flashCandidates = []string{
	quanneng.ID,    // 全能
	wukongburu.ID,  // 无孔不入
	tufaqixiang.ID, // 突发奇想
	dalishi.ID,     // 大力士
	xingyun.ID,     // 幸运
	chaofan.ID,     // 超凡
}

var jointStrike = combat.NewKiboJointStrike("炎羊冲撞", 40,
	combat.KiboHit{Frame: 40, Percent: []float64{251.1, 351.6, 452, 552.5, 652.9}},
)

var Definition = combat.NewKibo(combat.Gear{
	ID: "yanzhuojiaoyang", Name: "炎灼角羊", Rarity: "4星",
	ActiveSkill: "爆炎踏击", CooldownMS: 18_000, JointStrike: jointStrike,
	KiboElement: "fire", CastDurationMS: combat.FramesMS(114),
	Signature: []combat.KiboHit{
		{Count: 5, Percent: []float64{216.1, 259.3, 324.2, 389, 432.2}, ToughnessRatio: 0.242},
	},
	OrdinarySkills: []combat.KiboSkillTiming{
		{Frames: 115, CooldownMS: 10_000, Priority: 2, GCDMS: 2_000, SelfGroup: 2, SelfMS: 8_000, PublicMS: 2_000}, // 501005
		{Frames: 90, CooldownMS: 3_000, Priority: 2, GCDMS: 2_000, SelfGroup: 50_000, SelfMS: 2_000},               // 501010
	},
	InitialCandidates: initialCandidates, FlashCandidates: flashCandidates,
	Traits: []string{"元素之角"},
	Levels: combat.KiboLevels(combat.Stats{
		HP: 0.655, Attack: 1.3548, Defense: 0.6533, BreakPower: 1, Overlimit: 0.5888, CritRate: 0.4072, CritDamage: 1.5,
		EnergyPerSecond: 0.1869, AutoEnergyRecharge: 0.0003, AttackEnergyRecharge: 0.0003,
	}),
	SourceBonuses: []combat.Stats{
		2: {HPFlat: 1600, AttackFlat: 50, DefenseFlat: 42},
		3: {HPFlat: 3200, AttackFlat: 100, DefenseFlat: 84, BreakPower: 3, CritRate: 0.0455},
		4: {HPFlat: 6400, AttackFlat: 200, DefenseFlat: 168, BreakPower: 6, CritRate: 0.091},
		5: {HPFlat: 11200, AttackFlat: 350, DefenseFlat: 294, BreakPower: 9, CritRate: 0.1375},
		6: {HPFlat: 13500, AttackFlat: 450, DefenseFlat: 338, BreakPower: 25, CritRate: 0.3375},
	},
	Skills: map[string][]float64{
		"maxFireDamagePercent":       {1080.5, 1296.5, 1621, 1945, 2161},
		"kiboOverlimitPercent":       {kiboOverlimitPercent},
		"fireMarksConsumed":          {fireMarksConsumed},
		"durationMs":                 {durationMS},
		"kiboElementalDamagePercent": {hornPercent},
	},
}, newCard)
