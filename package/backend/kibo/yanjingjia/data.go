package yanjingjia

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
	baseOverlimitPercent     = 1.5
	shardCount               = 12
	durationMS               = 16_000
	overlimitPerStackPercent = 1.3
	maxStacks                = 10
	crystalDurationMS        = 30_000
)

var extraOverlimitCapPercent = []float64{7.5, 9, 11.3, 13.5, 15}

var extraOverlimitPer1000HPPercent = []float64{0.171, 0.214, 0.28, 0.343, 0.386}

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

var fireShardDamagePercent = []float64{156.6, 187.9, 234.9, 281.9, 313.2}

var jointStrike = combat.NewKiboJointStrike("炎晶突袭", 40,
	combat.KiboHit{Frame: 40, Percent: []float64{251.1, 351.6, 452, 552.5, 652.9}},
)

var Definition = combat.NewKibo(combat.Gear{
	ID: "yanjingjia", Name: "炎晶甲", Rarity: "4星",
	ActiveSkill: "炎晶爆袭", CooldownMS: 24_000, JointStrike: jointStrike,
	KiboElement: "fire", KiboSecondary: "earth", CastDurationMS: combat.FramesMS(115),
	Signature: []combat.KiboHit{
		{Count: shardCount, Percent: fireShardDamagePercent, ToughnessRatio: 0.269},
	},
	OrdinarySkills: []combat.KiboSkillTiming{
		{Frames: 205, CooldownMS: 17_000, Priority: 3, GCDMS: 2_000, SelfGroup: 3, SelfMS: 13_000, PublicMS: 2_000}, // 501042
		{Frames: 101, CooldownMS: 10_000, Priority: 2, GCDMS: 2_000, SelfGroup: 2, SelfMS: 10_000, PublicMS: 2_000}, // 506022
	},
	InitialCandidates: initialCandidates, FlashCandidates: flashCandidates,
	Traits: []string{"蓄能结晶"},
	Levels: combat.KiboLevels(combat.Stats{
		HP: 1.1612, Attack: 0.5735, Defense: 2.3974, BreakPower: 1, Overlimit: 0.5224, CritRate: 0.1325, CritDamage: 1.5,
		EnergyPerSecond: 0.1468, AutoEnergyRecharge: 0.0003, AttackEnergyRecharge: 0.0003,
	}),
	SourceBonuses: []combat.Stats{
		2: {HPFlat: 1600, AttackFlat: 50, DefenseFlat: 42},
		3: {HPFlat: 3200, AttackFlat: 100, DefenseFlat: 84, BreakPower: 3, Overlimit: 48, OverlimitCritRate: 0.05},
		4: {HPFlat: 6400, AttackFlat: 200, DefenseFlat: 168, BreakPower: 6, Overlimit: 96, OverlimitCritRate: 0.1},
		5: {HPFlat: 11200, AttackFlat: 350, DefenseFlat: 294, BreakPower: 9, Overlimit: 144, OverlimitCritRate: 0.152},
		6: {HPFlat: 13500, AttackFlat: 450, DefenseFlat: 338, BreakPower: 25, Overlimit: 336, OverlimitCritRate: 0.36},
	},
	Skills: map[string][]float64{
		"fireShardDamagePercent":         fireShardDamagePercent,
		"baseOverlimitPercent":           {baseOverlimitPercent},
		"extraOverlimitPer1000HPPercent": extraOverlimitPer1000HPPercent,
		"extraOverlimitCapPercent":       extraOverlimitCapPercent,
		"shardCount":                     {shardCount},
		"fireMarks":                      {1},
		"durationMs":                     {durationMS},
		"overlimitPerStackPercent":       {overlimitPerStackPercent},
		"maxStacks":                      {maxStacks},
		"crystalDurationMs":              {crystalDurationMS},
	},
}, newCard)
