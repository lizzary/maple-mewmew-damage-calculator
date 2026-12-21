package qiurishouwangzhe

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
	earthVulnerabilityPercent = 4.5
	durationMS                = 16_000
	kiboCritDamagePercent     = 22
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

var scytheDamagePercent = []float64{162.9, 195.5, 244.3, 293.2, 325.8}

var jointStrike = combat.NewKiboJointStrike("秋日突袭", 50,
	combat.KiboHit{Frame: 40, Percent: []float64{251.1, 351.6, 452, 552.5, 652.9}},
)

var Definition = combat.NewKibo(combat.Gear{
	ID: "qiurishouwangzhe", Name: "秋日守望者", Rarity: "4星",
	ActiveSkill: "镰舞风暴", CooldownMS: 24_000, JointStrike: jointStrike,
	KiboElement: "earth", CastDurationMS: combat.FramesMS(280),
	Signature: []combat.KiboHit{
		{Name: "镰舞风暴·旋转", Count: 6, Percent: scytheDamagePercent, ToughnessRatio: 0.162},
		{Name: "镰舞风暴·劈斩", Percent: []float64{325.8, 390.9, 488.6, 586.4, 651.5}, ToughnessRatio: 0.323},
		{Name: "镰舞风暴·余波", Count: 3, Percent: scytheDamagePercent, ToughnessRatio: 0.162},
	},
	OrdinarySkills: []combat.KiboSkillTiming{
		{Frames: 106, CooldownMS: 17_000, Priority: 3, GCDMS: 2_000, SelfGroup: 3, SelfMS: 17_000, PublicMS: 2_000}, // 506033
		{Frames: 100, CooldownMS: 5_000, Priority: 3, GCDMS: 2_000, SelfGroup: 50_000, SelfMS: 2_000},               // 506002
	},
	InitialCandidates: initialCandidates, FlashCandidates: flashCandidates,
	Traits: []string{"心眼"},
	Levels: combat.KiboLevels(combat.Stats{
		HP: 0.655, Attack: 1.3548, Defense: 0.4788, BreakPower: 1, Overlimit: 0.5888, CritRate: 0.4072, CritDamage: 1.5,
		EnergyPerSecond: 0.1067, AutoEnergyRecharge: 0.0005, AttackEnergyRecharge: 0.0005,
	}),
	SourceBonuses: []combat.Stats{
		2: {HPFlat: 1600, AttackFlat: 50, DefenseFlat: 42},
		3: {HPFlat: 3200, AttackFlat: 100, DefenseFlat: 84, BreakPower: 3, CritRate: 0.0455},
		4: {HPFlat: 6400, AttackFlat: 200, DefenseFlat: 168, BreakPower: 6, CritRate: 0.091},
		5: {HPFlat: 11200, AttackFlat: 350, DefenseFlat: 294, BreakPower: 9, CritRate: 0.1375},
		6: {HPFlat: 13500, AttackFlat: 450, DefenseFlat: 338, BreakPower: 25, CritRate: 0.3375},
	},
	Skills: map[string][]float64{
		"maxEarthSpinDamagePercent":  {977.4, 1173, 1465.8, 1759.2, 1954.8},
		"maxEarthSlashDamagePercent": {814.5, 977.4, 1221.5, 1466, 1628.9},
		"earthVulnerabilityPercent":  {earthVulnerabilityPercent},
		"durationMs":                 {durationMS},
		"kiboCritDamagePercent":      {kiboCritDamagePercent},
	},
}, newCard)
