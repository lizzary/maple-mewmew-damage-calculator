package yangmianhanlang

import (
	"maple/combat"
	"maple/kibo/factor/flash/chaofan"
	"maple/kibo/factor/flash/dalishi"
	"maple/kibo/factor/flash/quanneng"
	"maple/kibo/factor/flash/tufaqixiang"
	"maple/kibo/factor/flash/wukongburu"
	"maple/kibo/factor/flash/xingyun"
	"maple/kibo/factor/initial/kaixinguo"
	"maple/kibo/factor/initial/lingli"
)

const (
	sandFinisherName          = "十字强袭·扬沙击飞"
	clawName                  = "撕裂之爪"
	woundDamagePerTickPercent = 2
	earthMarks                = 1
	woundTickMS               = 1_000
	woundDurationMS           = 30_000
	woundMaxStacks            = 3
	extraHitChancePercent     = 20
	extraHitDamagePercent     = 46
	extraHitToughnessRatio    = 0.2
)

var initialCandidates = []string{
	lingli.ID,    // 凌厉
	kaixinguo.ID, // 开心果
}

var flashCandidates = []string{
	quanneng.ID,    // 全能
	wukongburu.ID,  // 无孔不入
	tufaqixiang.ID, // 突发奇想
	dalishi.ID,     // 大力士
	xingyun.ID,     // 幸运
	chaofan.ID,     // 超凡
}

var (
	sandDamagePercent  = []float64{81.4, 97.7, 122.2, 146.6, 162.9}
	swipeDamagePercent = []float64{162.9, 195.5, 244.3, 293.2, 325.8}
)

var jointStrike = combat.NewKiboJointStrike("悍狼猛击", 40,
	combat.KiboHit{Frame: 40, Percent: []float64{251.1, 351.6, 452, 552.5, 652.9}},
)

var Definition = combat.NewKibo(combat.Gear{
	ID: "yangmianhanlang", Name: "羊面悍狼", Rarity: "4星",
	ActiveSkill: "十字强袭", CooldownMS: 24_000, JointStrike: jointStrike,
	KiboElement: "earth", CastDurationMS: combat.FramesMS(258),
	Signature: []combat.KiboHit{
		{Name: "十字强袭·扬沙", Count: 2, Percent: sandDamagePercent, ToughnessRatio: 0.081},
		{Name: sandFinisherName, Percent: swipeDamagePercent, ToughnessRatio: 0.162},
		{Name: "十字强袭·抓击", Percent: swipeDamagePercent, ToughnessRatio: 0.162},
		{Name: "十字强袭·抓击", Percent: []float64{407.2, 488.6, 610.8, 733, 814.4}, ToughnessRatio: 0.404},
		{Name: "十字强袭·抓击", Count: 3, Percent: []float64{108.6, 130.3, 162.9, 195.5, 217.2}, ToughnessRatio: 0.108},
		{Name: "十字强袭·吼叫", Count: 5, Percent: sandDamagePercent, ToughnessRatio: 0.081},
	},
	OrdinarySkills: []combat.KiboSkillTiming{
		{Frames: 186, CooldownMS: 17_000, Priority: 3, GCDMS: 2_000, SelfGroup: 3, SelfMS: 17_000, PublicMS: 2_000}, // 506083
		{Frames: 96, CooldownMS: 4_000, Priority: 1, GCDMS: 2_000, SelfGroup: 1, SelfMS: 4_000, PublicMS: 2_000},    // 506051
	},
	InitialCandidates: initialCandidates, FlashCandidates: flashCandidates,
	Traits: []string{clawName},
	Levels: combat.KiboLevels(combat.Stats{
		HP: 0.5678, Attack: 1.3548, Defense: 0.4788, BreakPower: 1, Overlimit: 0.5888, CritRate: 0.4072, CritDamage: 1.5,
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
		"maxFirstEarthDamagePercent":  {325.7, 390.9, 488.7, 586.4, 651.6},
		"maxAmbushEarthDamagePercent": {1302.9, 1563.5, 1954.8, 2345.7, 2606.3},
		"woundDamagePerTickPercent":   {woundDamagePerTickPercent},
		"earthMarks":                  {earthMarks},
		"woundTickMs":                 {woundTickMS},
		"woundDurationMs":             {woundDurationMS},
		"woundMaxStacks":              {woundMaxStacks},
		"extraHitChancePercent":       {extraHitChancePercent},
		"extraHitDamagePercent":       {extraHitDamagePercent},
	},
}, newCard)
