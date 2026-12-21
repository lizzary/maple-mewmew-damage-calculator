package xunlang

import (
	"maple/combat"
	"maple/kibo/factor/flash/chaofan"
	"maple/kibo/factor/flash/dalishi"
	"maple/kibo/factor/flash/quanneng"
	"maple/kibo/factor/flash/tufaqixiang"
	"maple/kibo/factor/flash/wukongburu"
	"maple/kibo/factor/flash/xingyun"
	"maple/kibo/factor/initial/lingli"
	"maple/kibo/factor/initial/yonggan"
)

const (
	blades                      = 3
	tickMS                      = 500
	durationMS                  = 3_000
	kiboDamageAgainstDOTPercent = 14
)

var initialCandidates = []string{
	lingli.ID,  // 凌厉
	yonggan.ID, // 勇敢
}

var flashCandidates = []string{
	quanneng.ID,    // 全能
	wukongburu.ID,  // 无孔不入
	tufaqixiang.ID, // 突发奇想
	dalishi.ID,     // 大力士
	xingyun.ID,     // 幸运
	chaofan.ID,     // 超凡
}

var windDamagePerTickPercent = []float64{58.2, 69.8, 87.3, 104.7, 116.3}

var jointStrike = combat.NewKiboJointStrike("迅狼咬", 72,
	combat.KiboHit{Frame: 40, Percent: []float64{251.1, 351.6, 452, 552.5, 652.9}},
)

var Definition = combat.NewKibo(combat.Gear{
	ID: "xunlang", Name: "迅狼", Rarity: "3星",
	ActiveSkill: "迅风刃", CooldownMS: 18_000, JointStrike: jointStrike,
	KiboElement: "wind", CastDurationMS: combat.FramesMS(85),
	Signature: []combat.KiboHit{
		// 每枚风刃在 3 秒内接触 6 次，按直伤统一在收招时结算。
		{Count: blades * (durationMS / tickMS), Percent: windDamagePerTickPercent, ToughnessRatio: 0.058},
	},
	OrdinarySkills: []combat.KiboSkillTiming{
		{Frames: 105, CooldownMS: 5_000, Priority: 3, GCDMS: 2_000, SelfGroup: 1, SelfMS: 4_000, PublicMS: 2_000}, // 504001
		{Frames: 160, CooldownMS: 8_000, Priority: 4, GCDMS: 2_000, SelfGroup: 1, SelfMS: 4_000, PublicMS: 2_000}, // 504004
	},
	InitialCandidates: initialCandidates, FlashCandidates: flashCandidates,
	Traits: []string{"猎手嗅觉"},
	Levels: combat.KiboLevels(combat.Stats{
		HP: 0.5496, Attack: 1.304, Defense: 0.4536, BreakPower: 1, Overlimit: 0.5578, CritRate: 0.3919, CritDamage: 1.5,
		EnergyPerSecond: 0.1011, AutoEnergyRecharge: 0.0003, AttackEnergyRecharge: 0.0003,
	}),
	SourceBonuses: []combat.Stats{
		2: {HPFlat: 1600, AttackFlat: 50, DefenseFlat: 42},
		3: {HPFlat: 3200, AttackFlat: 100, DefenseFlat: 84, BreakPower: 3, CritRate: 0.0455},
		4: {HPFlat: 6400, AttackFlat: 200, DefenseFlat: 168, BreakPower: 6, CritRate: 0.091},
		5: {HPFlat: 11200, AttackFlat: 350, DefenseFlat: 294, BreakPower: 9, CritRate: 0.1375},
		6: {HPFlat: 13500, AttackFlat: 450, DefenseFlat: 338, BreakPower: 25, CritRate: 0.3375},
	},
	Skills: map[string][]float64{
		"windDamagePerTickPercent":    windDamagePerTickPercent,
		"blades":                      {blades},
		"tickMs":                      {tickMS},
		"durationMs":                  {durationMS},
		"kiboDamageAgainstDOTPercent": {kiboDamageAgainstDOTPercent},
	},
}, newCard)
