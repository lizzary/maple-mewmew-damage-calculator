package shuiyanwei

import (
	"maple/combat"
	"maple/kibo/factor/flash/chaofan"
	"maple/kibo/factor/flash/gancuililuo"
	"maple/kibo/factor/flash/lingqiaoconghui"
	"maple/kibo/factor/flash/xingyun"
	"maple/kibo/factor/flash/xinjirufen"
	"maple/kibo/factor/initial/congrong"
	"maple/kibo/factor/initial/jiejian"
)

const (
	baseDefensePercent = 3.6
	tauntDurationMS    = 10_000
	durationMS         = 16_000
	kiboDefensePercent = 28
)

var extraDefenseCapPercent = []float64{18, 21.6, 27, 32.4, 36}

var extraDefensePer100DefensePercent = []float64{1.8, 2.25, 2.925, 3.6, 4.05}

var initialCandidates = []string{
	jiejian.ID,  // 节俭
	congrong.ID, // 从容
}

var flashCandidates = []string{
	gancuililuo.ID,     // 干脆利落
	lingqiaoconghui.ID, // 灵巧聪慧
	xinjirufen.ID,      // 心急如焚
	xingyun.ID,         // 幸运
	chaofan.ID,         // 超凡
}

var jointStrike = combat.NewKiboJointStrike("岩卫重击", 56,
	combat.KiboHit{Frame: 40, Percent: []float64{251.1, 351.6, 452, 552.5, 652.9}},
)

var Definition = combat.NewKibo(combat.Gear{
	ID: "shuiyanwei", Name: "水岩卫", Rarity: "5星",
	ActiveSkill: "水波奔涌", CooldownMS: 18_000, JointStrike: jointStrike,
	KiboElement: "water", CastDurationMS: combat.FramesMS(130),
	Signature: []combat.KiboHit{
		{Count: 3, Percent: []float64{62.8, 75.4, 94.2, 113.1, 125.6}, ToughnessRatio: 0.404},
	},
	OrdinarySkills: []combat.KiboSkillTiming{
		{Frames: 274, CooldownMS: 17_000, Priority: 4, GCDMS: 2_000, SelfGroup: 50_000, SelfMS: 2_000}, // 502063
		{Frames: 105, CooldownMS: 10_000, Priority: 4, GCDMS: 2_000, SelfGroup: 50_000, SelfMS: 2_000}, // 502012
	},
	InitialCandidates: initialCandidates, FlashCandidates: flashCandidates,
	Traits: []string{"岩甲"},
	Levels: combat.KiboLevels(combat.Stats{
		HP: 1.3786, Attack: 0.595, Defense: 2.0875, BreakPower: 1, Overlimit: 0.5499, CritRate: 0.1374, CritDamage: 1.5,
		EnergyPerSecond: 0.1124, AutoEnergyRecharge: 0.0003, AttackEnergyRecharge: 0.0003,
	}),
	SourceBonuses: []combat.Stats{
		2: {HPFlat: 1600, AttackFlat: 50, DefenseFlat: 42},
		3: {HPFlat: 3200, AttackFlat: 100, DefenseFlat: 84, BreakPower: 3, Overlimit: 48, OverlimitCritRate: 0.05},
		4: {HPFlat: 6400, AttackFlat: 200, DefenseFlat: 168, BreakPower: 6, Overlimit: 96, OverlimitCritRate: 0.1},
		5: {HPFlat: 11200, AttackFlat: 350, DefenseFlat: 294, BreakPower: 9, Overlimit: 144, OverlimitCritRate: 0.152},
		6: {HPFlat: 13500, AttackFlat: 450, DefenseFlat: 338, BreakPower: 25, Overlimit: 336, OverlimitCritRate: 0.36},
	},
	Skills: map[string][]float64{
		"maxWaterDamagePercent":            {188.4, 226.2, 282.6, 339.3, 376.8},
		"baseDefensePercent":               {baseDefensePercent},
		"extraDefensePer100DefensePercent": extraDefensePer100DefensePercent,
		"extraDefenseCapPercent":           extraDefenseCapPercent,
		"tauntDurationMs":                  {tauntDurationMS},
		"waterMarks":                       {1},
		"durationMs":                       {durationMS},
		"kiboDefensePercent":               {kiboDefensePercent},
	},
}, newCard)
