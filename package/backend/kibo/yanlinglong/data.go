package yanlinglong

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
	firstFangPercent    = 40
	firstFangDurationMS = 16_000
	feathers            = 7
	centerFeatherName   = "焰翎利箭·中央火翎"
	fireMarksConsumed   = 1
	overlimitHits       = 1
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

var fireDamagePerFeatherPercent = []float64{232.7, 279.2, 349, 418.8, 465.4}

var jointStrike = combat.NewKiboJointStrike("焰翎撞击", 40,
	combat.KiboHit{Frame: 40, Percent: []float64{251.1, 351.6, 452, 552.5, 652.9}},
)

var Definition = combat.NewKibo(combat.Gear{
	ID: "yanlinglong", Name: "焰翎龙", Rarity: "4星",
	ActiveSkill: "焰翎利箭", CooldownMS: 24_000, JointStrike: jointStrike,
	KiboElement: "fire", CastDurationMS: combat.FramesMS(105),
	Signature: []combat.KiboHit{
		{Count: feathers / 2, Percent: fireDamagePerFeatherPercent, ToughnessRatio: 0.231},
		{Name: centerFeatherName, Percent: fireDamagePerFeatherPercent, ToughnessRatio: 0.231},
		{Count: feathers / 2, Percent: fireDamagePerFeatherPercent, ToughnessRatio: 0.231},
	},
	OrdinarySkills: []combat.KiboSkillTiming{
		{Frames: 120, CooldownMS: 17_000, Priority: 3, GCDMS: 2_000, SelfGroup: 3, SelfMS: 13_000, PublicMS: 2_000}, // 501006
		{Frames: 190, CooldownMS: 4_000, Priority: 2, GCDMS: 2_000, SelfGroup: 1, SelfMS: 3_000, PublicMS: 2_000},   // 501041
	},
	InitialCandidates: initialCandidates, FlashCandidates: flashCandidates,
	Traits: []string{"先制之牙"},
	Levels: combat.KiboLevels(combat.Stats{
		HP: 0.4949, Attack: 1.1515, Defense: 0.378, BreakPower: 1, Overlimit: 0.4649, CritRate: 0.3461, CritDamage: 1.5,
		EnergyPerSecond: 0.0843, AutoEnergyRecharge: 0.0003, AttackEnergyRecharge: 0.0003,
	}),
	SourceBonuses: []combat.Stats{
		2: {HPFlat: 1600, AttackFlat: 50, DefenseFlat: 42},
		3: {HPFlat: 3200, AttackFlat: 100, DefenseFlat: 84, BreakPower: 3, Overlimit: 48, OverlimitCritRate: 0.05},
		4: {HPFlat: 6400, AttackFlat: 200, DefenseFlat: 168, BreakPower: 6, Overlimit: 96, OverlimitCritRate: 0.1},
		5: {HPFlat: 11200, AttackFlat: 350, DefenseFlat: 294, BreakPower: 9, Overlimit: 144, OverlimitCritRate: 0.152},
		6: {HPFlat: 13500, AttackFlat: 450, DefenseFlat: 338, BreakPower: 25, Overlimit: 336, OverlimitCritRate: 0.36},
	},
	Skills: map[string][]float64{
		"fireDamagePerFeatherPercent":   fireDamagePerFeatherPercent,
		"feathers":                      {feathers},
		"fireMarksConsumed":             {fireMarksConsumed},
		"overlimitHits":                 {overlimitHits},
		"kiboDefensePenetrationPercent": {firstFangPercent},
		"penetrationDurationMs":         {firstFangDurationMS},
	},
}, newCard)
