package huolieying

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
	eagleEyeCritPercent  = 5.5
	eagleEyeBreakPercent = 13
	attackPercent        = 5 // 540005
	attackDurationMS     = 16_000
	fireMarks            = 1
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

var jointStrike = combat.NewKiboJointStrike("火烈激射", 40,
	combat.KiboHit{Frame: 40, Percent: []float64{251.1, 351.6, 452, 552.5, 652.9}},
)

var whirlwindPercent = []float64{90.5, 108.6, 135.7, 162.9, 181}

var Definition = combat.NewKibo(combat.Gear{
	ID: "huolieying", Name: "火烈鹰", Rarity: "3星",
	ActiveSkill: "烈火龙卷", CooldownMS: 24_000, JointStrike: jointStrike,
	KiboElement: "fire", CastDurationMS: combat.FramesMS(240),
	// 按五档说明上限取九次龙卷加一次突进。顺序按第 34 帧出弹、间隔 12 帧和第 105 帧突进推算。
	Signature: []combat.KiboHit{
		{Count: 6, Percent: whirlwindPercent, ToughnessRatio: 0.808},
		{Percent: []float64{814.4, 977.3, 1221.6, 1465.9, 1628.8}, ToughnessRatio: 0.09},
		{Count: 3, Percent: whirlwindPercent, ToughnessRatio: 0.808},
	},
	OrdinarySkills: []combat.KiboSkillTiming{
		{Frames: 110, CooldownMS: 4_000, Priority: 1, GCDMS: 2_000, SelfGroup: 1, SelfMS: 3_000, PublicMS: 2_000},  // 501004
		{Frames: 115, CooldownMS: 10_000, Priority: 2, GCDMS: 2_000, SelfGroup: 2, SelfMS: 8_000, PublicMS: 2_000}, // 501005
	},
	InitialCandidates: initialCandidates, FlashCandidates: flashCandidates,
	Traits: []string{"鹰眼"},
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
		"maxFireDamagePercent":       {1628.9, 1954.7, 2442.9, 2932, 3257.8},
		"fireMarks":                  {fireMarks},
		"kiboAttackPercent":          {attackPercent},
		"attackDurationMs":           {attackDurationMS},
		"kiboCritRatePercent":        {eagleEyeCritPercent},
		"kiboBreakEfficiencyPercent": {eagleEyeBreakPercent},
	},
}, newCard)
