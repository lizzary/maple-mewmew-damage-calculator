package jiadu

import (
	"maple/combat"
	"maple/kibo/factor/flash/chaofan"
	"maple/kibo/factor/flash/gancuililuo"
	"maple/kibo/factor/flash/lingqiaoconghui"
	"maple/kibo/factor/flash/xingyun"
	"maple/kibo/factor/flash/xinjirufen"
	"maple/kibo/factor/initial/kailang"
	"maple/kibo/factor/initial/kaixinguo"
)

const (
	furWeaknessPercent  = 6
	furReductionPercent = 20
	baseDefensePercent  = 3.6
	durationMS          = 15_000
	earthMarks          = 1
)

var extraDefenseCapPercent = []float64{18, 21.6, 27, 32.4, 36}

var extraDefensePer100DefensePercent = []float64{1.8, 2.25, 2.925, 3.6, 4.05}

var initialCandidates = []string{
	kaixinguo.ID, // 开心果
	kailang.ID,   // 开朗
}

var flashCandidates = []string{
	gancuililuo.ID,     // 干脆利落
	lingqiaoconghui.ID, // 灵巧聪慧
	xinjirufen.ID,      // 心急如焚
	xingyun.ID,         // 幸运
	chaofan.ID,         // 超凡
}

var jointStrike = combat.NewKiboJointStrike("加杜冲撞", 40,
	combat.KiboHit{Frame: 40, Percent: []float64{251.1, 351.6, 452, 552.5, 652.9}},
)

var Definition = combat.NewKibo(combat.Gear{
	ID: "jiadu", Name: "加杜", Rarity: "3星",
	ActiveSkill: "援护之域", CooldownMS: 24_000, JointStrike: jointStrike,
	KiboElement: "earth", CastDurationMS: combat.FramesMS(95),
	OrdinarySkills: []combat.KiboSkillTiming{
		{Frames: 101, CooldownMS: 10_000, Priority: 2, GCDMS: 2_000, SelfGroup: 2, SelfMS: 10_000, PublicMS: 2_000}, // 506052
		{Frames: 101, CooldownMS: 10_000, Priority: 2, GCDMS: 2_000, SelfGroup: 2, SelfMS: 10_000, PublicMS: 2_000}, // 506062
	},
	InitialCandidates: initialCandidates, FlashCandidates: flashCandidates,
	Traits: []string{"厚实毛发"},
	Levels: combat.KiboLevels(combat.Stats{
		HP: 1.2929, Attack: 0.552, Defense: 1.8581, BreakPower: 1, Overlimit: 0.4949, CritRate: 0.1275, CritDamage: 1.5,
		EnergyPerSecond: 0.1391, AutoEnergyRecharge: 0.0002, AttackEnergyRecharge: 0.0002,
	}),
	SourceBonuses: []combat.Stats{
		2: {HPFlat: 1600, AttackFlat: 50, DefenseFlat: 42},
		3: {HPFlat: 3200, AttackFlat: 100, DefenseFlat: 84, BreakPower: 3, CritRate: 0.0455},
		4: {HPFlat: 6400, AttackFlat: 200, DefenseFlat: 168, BreakPower: 6, CritRate: 0.091},
		5: {HPFlat: 11200, AttackFlat: 350, DefenseFlat: 294, BreakPower: 9, CritRate: 0.1375},
		6: {HPFlat: 13500, AttackFlat: 450, DefenseFlat: 338, BreakPower: 25, CritRate: 0.3375},
	},
	Skills: map[string][]float64{
		"baseDefensePercent":               {baseDefensePercent},
		"extraDefensePer100DefensePercent": extraDefensePer100DefensePercent,
		"extraDefenseCapPercent":           extraDefenseCapPercent,
		"durationMs":                       {durationMS},
		"earthMarks":                       {earthMarks},
		"fireAndThunderDamageTakenPercent": {furWeaknessPercent},
		"otherDamageReductionPercent":      {furReductionPercent},
	},
}, newCard)
