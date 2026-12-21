package dianjutang

import (
	"maple/combat"
	"maple/kibo/factor/flash/chaofan"
	"maple/kibo/factor/flash/dalishi"
	"maple/kibo/factor/flash/quanneng"
	"maple/kibo/factor/flash/tufaqixiang"
	"maple/kibo/factor/flash/wukongburu"
	"maple/kibo/factor/flash/xingyun"
	"maple/kibo/factor/initial/leibaoshizhe"
)

const (
	baseOverlimitCritRatePercent = 1.5
	conductivityPercent          = 14
	chargePercent                = 2.4
	maxChargeStacks              = 3
	chargeDurationMS             = 20000
	durationMS                   = 16000
)

var extraCritRateCap = []float64{9, 10.8, 13.5, 16.2, 18}

var perUnit = []float64{0.5, 0.62, 0.8, 0.98, 1.1}

var initialCandidates = []string{
	leibaoshizhe.ID, // 雷暴使者
}

var flashCandidates = []string{
	quanneng.ID,    // 全能
	wukongburu.ID,  // 无孔不入
	tufaqixiang.ID, // 突发奇想
	dalishi.ID,     // 大力士
	xingyun.ID,     // 幸运
	chaofan.ID,     // 超凡
}

var jointStrike = combat.NewKiboJointStrike("电锯冲击", 56,
	combat.KiboHit{Frame: 40, Percent: []float64{251.1, 351.6, 452, 552.5, 652.9}},
)

var Definition = combat.NewKibo(combat.Gear{
	ID: "dianjutang", Name: "电锯螳", Rarity: "6星",
	ActiveSkill: "雷暴旋风", CooldownMS: 24_000, JointStrike: jointStrike,
	KiboElement: "thunder", KiboSecondary: "light", CastDurationMS: combat.FramesMS(229),
	Signature: []combat.KiboHit{
		{Name: "雷暴旋风·挥砍", Count: 6, Percent: []float64{122, 146.4, 183, 219.6, 244}, ToughnessRatio: 0.108},
		{Name: "雷暴旋风·旋转挥砍", Count: 4, Percent: []float64{183, 219.6, 274.5, 329.5, 366.1}, ToughnessRatio: 0.162},
		{Name: "雷暴旋风·终击", Percent: []float64{366.1, 439.3, 549.1, 658.9, 732.1}, ToughnessRatio: 0.323},
	},
	OrdinarySkills: []combat.KiboSkillTiming{
		{Frames: 110, CooldownMS: 4_000, Priority: 1, GCDMS: 2_000, SelfGroup: 1, SelfMS: 1_600, PublicMS: 2_000},                              // 507051
		{Frames: 170, CooldownMS: 26_000, InitialCooldownMS: 13_000, Priority: 4, GCDMS: 2_000, SelfGroup: 4, SelfMS: 10_400, PublicMS: 2_000}, // 507014
	},
	InitialCandidates: initialCandidates, FlashCandidates: flashCandidates,
	Traits: []string{"快速充电", "导电体"},
	Levels: combat.KiboLevels(combat.Stats{
		HP: 0.6005, Attack: 1.4463, Defense: 0.5242, BreakPower: 1, Overlimit: 0.6446, CritRate: 0.4347, CritDamage: 1.5,
		EnergyPerSecond: 0.1169, AutoEnergyRecharge: 0.0003, AttackEnergyRecharge: 0.0003,
	}),
	SourceBonuses: []combat.Stats{
		2: {HPFlat: 1600, AttackFlat: 50, DefenseFlat: 42},
		3: {HPFlat: 3200, AttackFlat: 100, DefenseFlat: 84, BreakPower: 3, Overlimit: 48, OverlimitCritRate: 0.05},
		4: {HPFlat: 6400, AttackFlat: 200, DefenseFlat: 168, BreakPower: 6, Overlimit: 96, OverlimitCritRate: 0.1},
		5: {HPFlat: 11200, AttackFlat: 350, DefenseFlat: 294, BreakPower: 9, Overlimit: 144, OverlimitCritRate: 0.152},
		6: {HPFlat: 13500, AttackFlat: 450, DefenseFlat: 338, BreakPower: 25, Overlimit: 336, OverlimitCritRate: 0.36},
	},
	Skills: map[string][]float64{
		"maxThunderDamagePercent":             {1830.1, 2196.1, 2745.1, 3294.5, 3660.5},
		"baseOverlimitCritRatePercent":        {baseOverlimitCritRatePercent},
		"extraCritRatePer100OverlimitPercent": perUnit,
		"extraOverlimitCritRateCapPercent":    extraCritRateCap,
		"thunderMarks":                        {1},
		"thunderDamagePercent":                {conductivityPercent},
		"kiboCritRatePerStackPercent":         {chargePercent},
		"maxChargeStacks":                     {maxChargeStacks},
	},
}, newCard)
