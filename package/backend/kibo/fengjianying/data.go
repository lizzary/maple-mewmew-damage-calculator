package fengjianying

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
	eagleEyeCritPercent    = 5.5
	eagleEyeBreakPercent   = 13
	breakEfficiencyPercent = 12.5
	durationMS             = 16_000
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

var windDamagePercent = []float64{1464.3, 1757.1, 2196.4, 2635.7, 2928.5}

var jointStrike = combat.NewKiboJointStrike("风剪刺击", 40,
	combat.KiboHit{Frame: 40, Percent: []float64{251.1, 351.6, 452, 552.5, 652.9}},
)

var Definition = combat.NewKibo(combat.Gear{
	ID: "fengjianying", Name: "风剪鹰", Rarity: "4星",
	ActiveSkill: "风锐翼展", CooldownMS: 24_000, JointStrike: jointStrike,
	KiboElement: "wind", CastDurationMS: combat.FramesMS(115),
	Signature: []combat.KiboHit{
		{Percent: windDamagePercent, ToughnessRatio: 1.616},
	},
	OrdinarySkills: []combat.KiboSkillTiming{
		{Frames: 94, CooldownMS: 4_000, Priority: 4, GCDMS: 2_000, SelfGroup: 1, SelfMS: 4_000, PublicMS: 2_000},    // 504051
		{Frames: 174, CooldownMS: 17_000, Priority: 5, GCDMS: 2_000, SelfGroup: 3, SelfMS: 17_000, PublicMS: 2_000}, // 504073
	},
	InitialCandidates: initialCandidates, FlashCandidates: flashCandidates,
	Traits: []string{"鹰眼"},
	Levels: combat.KiboLevels(combat.Stats{
		HP: 0.655, Attack: 1.3548, Defense: 0.4788, BreakPower: 1, Overlimit: 0.5888, CritRate: 0.4072, CritDamage: 1.5,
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
		"breakEfficiencyPercent":     {breakEfficiencyPercent},
		"windDamagePercent":          windDamagePercent,
		"windMarks":                  {1},
		"durationMs":                 {durationMS},
		"kiboCritRatePercent":        {eagleEyeCritPercent},
		"kiboBreakEfficiencyPercent": {eagleEyeBreakPercent},
	},
}, newCard)
