package rongyishu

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
	furSkillDamagePercent       = 80
	orbs                        = 5
	orbDurationMS               = 10_000
	thunderMarksConsumed        = 1
	overlimitHits               = 1
	dischargeStart              = 2
	vulnerabilityContact        = 7
	thunderVulnerabilityPercent = 4.1
	vulnerabilityDurationMS     = 12_000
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

var dischargePercent = []float64{61.1, 73.3, 91.6, 109.9, 122.2}

var jointStrike = combat.NewKiboJointStrike("翼鼠挥击", 40,
	combat.KiboHit{Frame: 40, Percent: []float64{251.1, 351.6, 452, 552.5, 652.9}},
)

var Definition = combat.NewKibo(combat.Gear{
	ID: "rongyishu", Name: "绒翼鼠", Rarity: "4星",
	ActiveSkill: "过载放电", CooldownMS: 24_000, JointStrike: jointStrike,
	KiboElement: "thunder", CastDurationMS: combat.FramesMS(301),
	// 单目标上限为一次冲撞、七次放电和一次爆发。每枚球形闪电碰撞两次、放出六道子弹。
	Signature: []combat.KiboHit{
		{Count: 8, Percent: dischargePercent, ToughnessRatio: 0.061},
		{Percent: []float64{162.9, 195.5, 244.3, 293.2, 325.8}, ToughnessRatio: 0.162},
		{Count: orbs * 2, Percent: dischargePercent, ToughnessRatio: 0.061},
		{Count: orbs * 6, Percent: []float64{122.2, 146.6, 183.2, 219.9, 244.3}, ToughnessRatio: 0.121},
	},
	InitialCandidates: initialCandidates, FlashCandidates: flashCandidates,
	Traits: []string{"温暖绒毛"},
	Levels: combat.KiboLevels(combat.Stats{
		HP: 0.8558, Attack: 1.0075, Defense: 1.2637, BreakPower: 1.5, Overlimit: 0.5888, CritRate: 0.2698, CritDamage: 1.5,
		EnergyPerSecond: 0.1869, AutoEnergyRecharge: 0.0005, AttackEnergyRecharge: 0.0005,
	}),
	SourceBonuses: []combat.Stats{
		2: {HPFlat: 1600, AttackFlat: 50, DefenseFlat: 42},
		3: {HPFlat: 3200, AttackFlat: 100, DefenseFlat: 84, BreakPower: 3, CritRate: 0.0455},
		4: {HPFlat: 6400, AttackFlat: 200, DefenseFlat: 168, BreakPower: 6, CritRate: 0.091},
		5: {HPFlat: 11200, AttackFlat: 350, DefenseFlat: 294, BreakPower: 9, CritRate: 0.1375},
		6: {HPFlat: 13500, AttackFlat: 450, DefenseFlat: 338, BreakPower: 25, CritRate: 0.3375},
	},
	Skills: map[string][]float64{
		"maxThunderDamagePercent":       {651.7, 781.9, 977.1, 1172.4, 1303.4},
		"maxThunderDamagePerOrbPercent": {855.4, 1026.2, 1282.4, 1539.2, 1710.2},
		"orbs":                          {orbs},
		"orbDurationMs":                 {orbDurationMS},
		"thunderMarksConsumed":          {thunderMarksConsumed},
		"thunderVulnerabilityPercent":   {thunderVulnerabilityPercent},
		"vulnerabilityDurationMs":       {vulnerabilityDurationMS},
		"overlimitHits":                 {overlimitHits},
		"kiboSkillDamagePercent":        {furSkillDamagePercent},
	},
}, newCard)
