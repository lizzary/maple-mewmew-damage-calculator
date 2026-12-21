package jiaodouxi

import (
	"maple/combat"
	"maple/kibo/factor/flash/chaofan"
	"maple/kibo/factor/flash/dalishi"
	"maple/kibo/factor/flash/quanneng"
	"maple/kibo/factor/flash/tufaqixiang"
	"maple/kibo/factor/flash/wukongburu"
	"maple/kibo/factor/flash/xingyun"
	"maple/kibo/factor/initial/wanqiangdouzhi"
)

const (
	hunterAttackPercent = 15
	bossAttackPercent   = 10
	baseAttackPercent   = 1.5
	durationMS          = 16000
)

var extraAttackCap = []float64{7.5, 9, 11.3, 13.5, 15}

var perUnit = []float64{0.2308, 0.2885, 0.3769, 0.4615, 0.5192}

var initialCandidates = []string{
	wanqiangdouzhi.ID, // 顽强斗志
}

var flashCandidates = []string{
	quanneng.ID,    // 全能
	wukongburu.ID,  // 无孔不入
	tufaqixiang.ID, // 突发奇想
	dalishi.ID,     // 大力士
	xingyun.ID,     // 幸运
	chaofan.ID,     // 超凡
}

var jointStrike = combat.NewKiboJointStrike("角斗猛刺", 40,
	combat.KiboHit{Frame: 40, Percent: []float64{251.1, 351.6, 452, 552.5, 652.9}},
)

var Definition = combat.NewKibo(combat.Gear{
	ID: "jiaodouxi", Name: "角斗蜥", Rarity: "6星",
	ActiveSkill: "角斗重锤", CooldownMS: 24_000, JointStrike: jointStrike,
	KiboElement: "earth", CastDurationMS: combat.FramesMS(233),
	Signature: []combat.KiboHit{
		{Count: 3, Percent: []float64{665.1, 798.1, 997.6, 1197.2, 1330.2}, ToughnessRatio: 0.539},
	},
	OrdinarySkills: []combat.KiboSkillTiming{
		{Frames: 105, CooldownMS: 8_000, Priority: 4, GCDMS: 2_000, SelfGroup: 50_000, SelfMS: 2_000},               // 506007
		{Frames: 106, CooldownMS: 17_000, Priority: 3, GCDMS: 2_000, SelfGroup: 3, SelfMS: 17_000, PublicMS: 2_000}, // 506033
	},
	InitialCandidates: initialCandidates, FlashCandidates: flashCandidates,
	Traits: []string{"角斗者", "资深猎手"},
	Levels: combat.KiboLevels(combat.Stats{
		HP: 0.5144, Attack: 1.4666, Defense: 0.5343, BreakPower: 1, Overlimit: 1.3976, CritRate: 0.3479, CritDamage: 1.5,
		EnergyPerSecond: 0.1191, AutoEnergyRecharge: 0.0007, AttackEnergyRecharge: 0.0007,
	}),
	SourceBonuses: []combat.Stats{
		2: {HPFlat: 1600, AttackFlat: 50, DefenseFlat: 42},
		3: {HPFlat: 3200, AttackFlat: 100, DefenseFlat: 84, BreakPower: 3, CritRate: 0.0455},
		4: {HPFlat: 6400, AttackFlat: 200, DefenseFlat: 168, BreakPower: 6, CritRate: 0.091},
		5: {HPFlat: 11200, AttackFlat: 350, DefenseFlat: 294, BreakPower: 9, CritRate: 0.1375},
		6: {HPFlat: 13500, AttackFlat: 450, DefenseFlat: 338, BreakPower: 25, CritRate: 0.3375},
	},
	Skills: map[string][]float64{
		"maxEarthDamagePercent":          {1995.3, 2394.3, 2992.8, 3591.6, 3990.6},
		"baseAttackPercent":              {baseAttackPercent},
		"extraAttackPer100AttackPercent": perUnit,
		"extraAttackCapPercent":          extraAttackCap,
		"kiboAttackAgainstBossPercent":   {bossAttackPercent},
		"kiboAttackAgainstBrokenPercent": {hunterAttackPercent},
	},
}, newCard)
