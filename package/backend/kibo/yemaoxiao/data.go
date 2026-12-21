package yemaoxiao

import (
	"maple/combat"
	"maple/kibo/factor/flash/chaofan"
	"maple/kibo/factor/flash/gancuililuo"
	"maple/kibo/factor/flash/lingqiaoconghui"
	"maple/kibo/factor/flash/quanneng"
	"maple/kibo/factor/flash/wukongburu"
	"maple/kibo/factor/flash/xinjirufen"
	"maple/kibo/factor/initial/wenjian"
	"maple/kibo/factor/initial/xingdongpai"
)

const (
	clawName                     = "撕裂之爪"
	baseDarkVulnerabilityPercent = 1.5
	slamsBeforeFinal             = 2
	durationMS                   = 16_000
	extraHitChancePercent        = 20
	extraHitDamagePercent        = 46
	extraHitToughnessRatio       = 0.2
)

var extraDarkVulnerabilityCapPercent = []float64{7.5, 9, 11.3, 13.5, 15}

var extraDarkVulnerabilityPer100OverlimitPercent = []float64{0.4, 0.5, 0.6533, 0.8, 0.9}

var initialCandidates = []string{
	wenjian.ID,     // 稳健
	xingdongpai.ID, // 行动派
}

var flashCandidates = []string{
	gancuililuo.ID,     // 干脆利落
	wukongburu.ID,      // 无孔不入
	lingqiaoconghui.ID, // 灵巧聪慧
	quanneng.ID,        // 全能
	xinjirufen.ID,      // 心急如焚
	chaofan.ID,         // 超凡
}

var slamContactPercent = []float64{189.4, 227.3, 284.1, 341, 378.8}

var jointStrike = combat.NewKiboJointStrike("夜鸮冲击", 56,
	combat.KiboHit{Frame: 40, Percent: []float64{251.1, 351.6, 452, 552.5, 652.9}},
)

var Definition = combat.NewKibo(combat.Gear{
	ID: "yemaoxiao", Name: "夜猫鸮", Rarity: "4星",
	ActiveSkill: "暗影下压", CooldownMS: 24_000, JointStrike: jointStrike,
	KiboElement: "dark", CastDurationMS: combat.FramesMS(289),
	Signature: []combat.KiboHit{
		// 前两次下砸各两段；末次先砸一段，再追加三段。
		{Name: "暗影下压·下砸", Count: 2 * slamsBeforeFinal, Percent: slamContactPercent, ToughnessRatio: 0.194},
		{Name: "暗影下压·终击", Percent: slamContactPercent, ToughnessRatio: 0.194},
		{Name: "暗影下压·终击", Count: 3, Percent: []float64{210.5, 252.6, 315.7, 378.8, 420.9}, ToughnessRatio: 0.215},
	},
	InitialCandidates: initialCandidates, FlashCandidates: flashCandidates,
	Traits: []string{clawName},
	Levels: combat.KiboLevels(combat.Stats{
		HP: 0.8208, Attack: 1.2246, Defense: 0.7841, BreakPower: 1.5, Overlimit: 0.5224, CritRate: 0.3042, CritDamage: 1.5,
		EnergyPerSecond: 0.1869, AutoEnergyRecharge: 0.0008, AttackEnergyRecharge: 0.0008,
	}),
	SourceBonuses: []combat.Stats{
		2: {HPFlat: 1600, AttackFlat: 50, DefenseFlat: 42},
		3: {HPFlat: 3200, AttackFlat: 100, DefenseFlat: 84, BreakPower: 3, CritRate: 0.0455},
		4: {HPFlat: 6400, AttackFlat: 200, DefenseFlat: 168, BreakPower: 6, CritRate: 0.091},
		5: {HPFlat: 11200, AttackFlat: 350, DefenseFlat: 294, BreakPower: 9, CritRate: 0.1375},
		6: {HPFlat: 13500, AttackFlat: 450, DefenseFlat: 338, BreakPower: 25, CritRate: 0.3375},
	},
	Skills: map[string][]float64{
		"maxDarkDamagePerSlamPercent":                  {378.8, 454.6, 568.2, 682, 757.6},
		"finalDarkDamagePercent":                       {820.9, 985.1, 1231.2, 1477.4, 1641.5},
		"baseDarkVulnerabilityPercent":                 {baseDarkVulnerabilityPercent},
		"extraDarkVulnerabilityPer100OverlimitPercent": extraDarkVulnerabilityPer100OverlimitPercent,
		"extraDarkVulnerabilityCapPercent":             extraDarkVulnerabilityCapPercent,
		"slamsBeforeFinal":                             {slamsBeforeFinal},
		"durationMs":                                   {durationMS},
		"extraHitChancePercent":                        {extraHitChancePercent},
		"extraHitDamagePercent":                        {extraHitDamagePercent},
	},
}, newCard)
