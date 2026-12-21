package lierankuangsha

import (
	"maple/combat"
	"maple/kibo/factor/flash/chaofan"
	"maple/kibo/factor/flash/dalishi"
	"maple/kibo/factor/flash/quanneng"
	"maple/kibo/factor/flash/tufaqixiang"
	"maple/kibo/factor/flash/wukongburu"
	"maple/kibo/factor/flash/xingyun"
	"maple/kibo/factor/initial/fenfa"
	"maple/kibo/factor/initial/lingli"
)

const (
	waterMarks      = 1
	lowHeatMS       = 20_000
	highHeatMS      = 40_000
	lowHeatPercent  = 5
	highHeatPercent = 10
	// 高热在第 151 帧切换为 91 帧的火属性派生。
	highHeatFrames = 151 + 91
)

var initialCandidates = []string{
	lingli.ID, // 凌厉
	fenfa.ID,  // 奋发
}

var flashCandidates = []string{
	quanneng.ID,    // 全能
	wukongburu.ID,  // 无孔不入
	tufaqixiang.ID, // 突发奇想
	dalishi.ID,     // 大力士
	xingyun.ID,     // 幸运
	chaofan.ID,     // 超凡
}

var jointStrike = combat.NewKiboJointStrike("狂鲨激流", 40,
	combat.KiboHit{Frame: 40, Percent: []float64{251.1, 351.6, 452, 552.5, 652.9}},
)

var Definition = combat.NewKibo(combat.Gear{
	ID: "lierankuangsha", Name: "猎燃狂鲨", Rarity: "5星",
	ActiveSkill: "潜行狂鲨", CooldownMS: 16_000, JointStrike: jointStrike,
	KiboElement: "water", KiboSecondary: "fire",
	CastDurationMS: combat.FramesMS(243),
	Signature: []combat.KiboHit{
		{Count: 2, Percent: []float64{271.5, 325.8, 407.2, 488.6, 542.9}, ToughnessRatio: 0.215},
		{Count: 6, Percent: []float64{135.7, 162.9, 203.6, 244.3, 271.5}, ToughnessRatio: 0.108},
	},
	InitialCandidates: initialCandidates, FlashCandidates: flashCandidates,
	Traits: []string{"蓄力燃烧"},
	Levels: combat.KiboLevels(combat.Stats{
		HP: 0.586, Attack: 1.4056, Defense: 0.5041, BreakPower: 1, Overlimit: 0.6198, CritRate: 0.4225, CritDamage: 1.5,
		EnergyPerSecond: 0.1124, AutoEnergyRecharge: 0.0005, AttackEnergyRecharge: 0.0005,
	}),
	SourceBonuses: []combat.Stats{
		2: {HPFlat: 1600, AttackFlat: 50, DefenseFlat: 42},
		3: {HPFlat: 3200, AttackFlat: 100, DefenseFlat: 84, BreakPower: 3, CritRate: 0.0455},
		4: {HPFlat: 6400, AttackFlat: 200, DefenseFlat: 168, BreakPower: 6, CritRate: 0.091},
		5: {HPFlat: 11200, AttackFlat: 350, DefenseFlat: 294, BreakPower: 9, CritRate: 0.1375},
		6: {HPFlat: 13500, AttackFlat: 450, DefenseFlat: 338, BreakPower: 25, CritRate: 0.3375},
	},
	Skills: map[string][]float64{
		"maxSlashDamagePercent":   {543, 651.6, 814.4, 977.2, 1085.8},
		"maxImpactDamagePercent":  {814.2, 977.4, 1221.6, 1465.8, 1629},
		"waterMarks":              {waterMarks},
		"lowHeatMs":               {lowHeatMS},
		"highHeatMs":              {highHeatMS},
		"lowHeatCritRatePercent":  {lowHeatPercent},
		"highHeatCritRatePercent": {highHeatPercent},
	},
}, newCard)
