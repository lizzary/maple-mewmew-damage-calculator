package liebao

import (
	"maple/combat"
	"maple/kibo/factor/flash/chaofan"
	"maple/kibo/factor/flash/dalishi"
	"maple/kibo/factor/flash/quanneng"
	"maple/kibo/factor/flash/tufaqixiang"
	"maple/kibo/factor/flash/wukongburu"
	"maple/kibo/factor/flash/xingyun"
	"maple/kibo/factor/initial/danshi"
	"maple/kibo/factor/initial/lingli"
)

const (
	burnChancePercent        = 10
	burnDamagePerTickPercent = 4
	burnTickMS               = 1_000
	burnDurationMS           = 16_000
)

var initialCandidates = []string{
	lingli.ID, // 凌厉
	danshi.ID, // 胆识
}

var flashCandidates = []string{
	quanneng.ID,    // 全能
	wukongburu.ID,  // 无孔不入
	tufaqixiang.ID, // 突发奇想
	dalishi.ID,     // 大力士
	xingyun.ID,     // 幸运
	chaofan.ID,     // 超凡
}

var jointStrike = combat.NewKiboJointStrike("烈豹猛击", 40,
	combat.KiboHit{Frame: 40, Percent: []float64{251.1, 351.6, 452, 552.5, 652.9}},
)

var Definition = combat.NewKibo(combat.Gear{
	ID: "liebao", Name: "烈豹", Rarity: "5星",
	ActiveSkill: "爆破爪", CooldownMS: 24_000, JointStrike: jointStrike,
	KiboElement: "fire", CastDurationMS: combat.FramesMS(78),
	Signature: []combat.KiboHit{
		{Percent: []float64{325.8, 390.9, 488.6, 586.4, 651.5}, ToughnessRatio: 0.323},
		{Count: 6, Percent: []float64{217.2, 260.6, 325.8, 390.9, 434.3}, ToughnessRatio: 0.215},
	},
	OrdinarySkills: []combat.KiboSkillTiming{
		{Frames: 120, CooldownMS: 17_000, Priority: 3, GCDMS: 2_000, SelfGroup: 3, SelfMS: 13_000, PublicMS: 2_000}, // 501006
		{Frames: 122, CooldownMS: 10_000, Priority: 2, GCDMS: 2_000, SelfGroup: 2, SelfMS: 8_000, PublicMS: 2_000},  // 501012
	},
	InitialCandidates: initialCandidates, FlashCandidates: flashCandidates,
	Traits: []string{"引火体质"},
	Levels: combat.KiboLevels(combat.Stats{
		HP: 0.586, Attack: 1.4056, Defense: 0.5041, BreakPower: 1, Overlimit: 0.6198, CritRate: 0.4225, CritDamage: 1.5,
		EnergyPerSecond: 0.1124, AutoEnergyRecharge: 0.0004, AttackEnergyRecharge: 0.0004,
	}),
	SourceBonuses: []combat.Stats{
		2: {HPFlat: 1600, AttackFlat: 50, DefenseFlat: 42},
		3: {HPFlat: 3200, AttackFlat: 100, DefenseFlat: 84, BreakPower: 3, CritRate: 0.0455},
		4: {HPFlat: 6400, AttackFlat: 200, DefenseFlat: 168, BreakPower: 6, CritRate: 0.091},
		5: {HPFlat: 11200, AttackFlat: 350, DefenseFlat: 294, BreakPower: 9, CritRate: 0.1375},
		6: {HPFlat: 13500, AttackFlat: 450, DefenseFlat: 338, BreakPower: 25, CritRate: 0.3375},
	},
	Skills: map[string][]float64{
		"maxFireDamagePercent":     {1629, 1954.5, 2443.4, 2931.8, 3257.3},
		"burnChancePercent":        {burnChancePercent},
		"burnDamagePerTickPercent": {burnDamagePerTickPercent},
		"burnTickMs":               {burnTickMS},
		"burnDurationMs":           {burnDurationMS},
	},
}, newCard)
