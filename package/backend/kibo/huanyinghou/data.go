package huanyinghou

import (
	"maple/combat"
	"maple/kibo/factor/flash/chaofan"
	"maple/kibo/factor/flash/dalishi"
	"maple/kibo/factor/flash/quanneng"
	"maple/kibo/factor/flash/tufaqixiang"
	"maple/kibo/factor/flash/wukongburu"
	"maple/kibo/factor/flash/xingyun"
	"maple/kibo/factor/initial/danshi"
	"maple/kibo/factor/initial/yonggan"
)

const (
	kiboCritDamagePercent     = 4.5
	durationMS                = 16_000
	thunderMarks              = 1
	woundDamagePerTickPercent = 2
	woundTickMS               = 1_000
	woundDurationMS           = 30_000
	woundMaxStacks            = 3
)

var initialCandidates = []string{
	yonggan.ID, // 勇敢
	danshi.ID,  // 胆识
}

var flashCandidates = []string{
	quanneng.ID,    // 全能
	wukongburu.ID,  // 无孔不入
	tufaqixiang.ID, // 突发奇想
	dalishi.ID,     // 大力士
	xingyun.ID,     // 幸运
	chaofan.ID,     // 超凡
}

var jointStrike = combat.NewKiboJointStrike("环影雷爪", 56,
	combat.KiboHit{Frame: 40, Percent: []float64{251.1, 351.6, 452, 552.5, 652.9}},
)

var Definition = combat.NewKibo(combat.Gear{
	ID: "huanyinghou", Name: "环影猴", Rarity: "4星",
	ActiveSkill: "环影连击", CooldownMS: 24_000, JointStrike: jointStrike,
	KiboElement: "thunder", CastDurationMS: combat.FramesMS(230),
	Signature: []combat.KiboHit{
		{Count: 11, Percent: []float64{148.1, 177.7, 222.1, 266.5, 296.1}, ToughnessRatio: 0.147},
	},
	OrdinarySkills: []combat.KiboSkillTiming{
		{Frames: 140, CooldownMS: 17_000, InitialCooldownMS: 8_000, Priority: 3, GCDMS: 2_000, SelfGroup: 3, SelfMS: 6_800, PublicMS: 2_000}, // 507043
		{Frames: 110, CooldownMS: 4_000, Priority: 1, GCDMS: 2_000, SelfGroup: 1, SelfMS: 1_600, PublicMS: 2_000},                            // 507021
	},
	InitialCandidates: initialCandidates, FlashCandidates: flashCandidates,
	Traits: []string{"钢尾"},
	Levels: combat.KiboLevels(combat.Stats{
		HP: 0.8121, Attack: 1.0075, Defense: 1.0893, BreakPower: 1, Overlimit: 0.5888, CritRate: 0.2698, CritDamage: 1.5,
		EnergyPerSecond: 0.1067, AutoEnergyRecharge: 0.0005, AttackEnergyRecharge: 0.0005,
	}),
	SourceBonuses: []combat.Stats{
		2: {HPFlat: 1600, AttackFlat: 50, DefenseFlat: 42},
		3: {HPFlat: 3200, AttackFlat: 100, DefenseFlat: 84, BreakPower: 3, CritRate: 0.0455},
		4: {HPFlat: 6400, AttackFlat: 200, DefenseFlat: 168, BreakPower: 6, CritRate: 0.091},
		5: {HPFlat: 11200, AttackFlat: 350, DefenseFlat: 294, BreakPower: 9, CritRate: 0.1375},
		6: {HPFlat: 13500, AttackFlat: 450, DefenseFlat: 338, BreakPower: 25, CritRate: 0.3375},
	},
	Skills: map[string][]float64{
		"maxThunderDamagePercent":   {1629.1, 1954.7, 2443.1, 2931.5, 3257.1},
		"kiboCritDamagePercent":     {kiboCritDamagePercent},
		"durationMs":                {durationMS},
		"thunderMarks":              {thunderMarks},
		"woundDamagePerTickPercent": {woundDamagePerTickPercent},
		"woundTickMs":               {woundTickMS},
		"woundDurationMs":           {woundDurationMS},
		"woundMaxStacks":            {woundMaxStacks},
	},
}, newCard)
