package lieyanjiaoniu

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
	hornPercent       = 14
	baseAttackPercent = 0.9
	durationMS        = 16_000
)

var extraAttackCapPercent = []float64{4.5, 5.4, 6.8, 8.1, 9}

var extraAttackPer100AttackPercent = []float64{0.1385, 0.1731, 0.2269, 0.2769, 0.3115}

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

var jointStrike = combat.NewKiboJointStrike("烈焰顶", 40,
	combat.KiboHit{Frame: 40, Percent: []float64{251.1, 351.6, 452, 552.5, 652.9}},
)

var Definition = combat.NewKibo(combat.Gear{
	ID: "lieyanjiaoniu", Name: "烈焰角牛", Rarity: "5星",
	ActiveSkill: "烈焰冲击", CooldownMS: 18_000, JointStrike: jointStrike,
	KiboElement: "fire", CastDurationMS: combat.FramesMS(178),
	Signature: []combat.KiboHit{
		{Count: 6, Percent: []float64{197.2, 236.6, 295.8, 354.9, 394.3}, ToughnessRatio: 0.202},
	},
	OrdinarySkills: []combat.KiboSkillTiming{
		{Frames: 266, CooldownMS: 17_000, Priority: 3, SelfGroup: 3, SelfMS: 13_000, PublicMS: 2_000},              // 501015
		{Frames: 122, CooldownMS: 10_000, Priority: 2, GCDMS: 2_000, SelfGroup: 2, SelfMS: 8_000, PublicMS: 2_000}, // 501012
	},
	InitialCandidates: initialCandidates, FlashCandidates: flashCandidates,
	Traits: []string{"元素之角"},
	Levels: combat.KiboLevels(combat.Stats{
		HP: 0.676, Attack: 1.4056, Defense: 0.5041, BreakPower: 1, Overlimit: 0.6198, CritRate: 0.4225, CritDamage: 1.5,
		EnergyPerSecond: 0.1124, AutoEnergyRecharge: 0.0006, AttackEnergyRecharge: 0.0006,
	}),
	SourceBonuses: []combat.Stats{
		2: {HPFlat: 1600, AttackFlat: 50, DefenseFlat: 42},
		3: {HPFlat: 3200, AttackFlat: 100, DefenseFlat: 84, BreakPower: 3, CritRate: 0.0455},
		4: {HPFlat: 6400, AttackFlat: 200, DefenseFlat: 168, BreakPower: 6, CritRate: 0.091},
		5: {HPFlat: 11200, AttackFlat: 350, DefenseFlat: 294, BreakPower: 9, CritRate: 0.1375},
		6: {HPFlat: 13500, AttackFlat: 450, DefenseFlat: 338, BreakPower: 25, CritRate: 0.3375},
	},
	Skills: map[string][]float64{
		"maxFireDamagePercent":           {1183.2, 1419.6, 1774.8, 2129.4, 2365.8},
		"baseAttackPercent":              {baseAttackPercent},
		"extraAttackPer100AttackPercent": extraAttackPer100AttackPercent,
		"extraAttackCapPercent":          extraAttackCapPercent,
		"durationMs":                     {durationMS},
		"kiboElementalDamagePercent":     {hornPercent},
	},
}, newCard)
