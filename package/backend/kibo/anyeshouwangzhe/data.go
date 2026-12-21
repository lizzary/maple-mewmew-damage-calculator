package anyeshouwangzhe

import (
	"maple/combat"
	"maple/kibo/factor/flash/chaofan"
	"maple/kibo/factor/flash/dalishi"
	"maple/kibo/factor/flash/quanneng"
	"maple/kibo/factor/flash/tufaqixiang"
	"maple/kibo/factor/flash/wukongburu"
	"maple/kibo/factor/flash/xingyun"
	"maple/kibo/factor/initial/fenfa"
	"maple/kibo/factor/initial/zhuanzhu"
)

const (
	leapsBeforeFinal              = 2
	darkMarksConsumed             = 1
	overlimitHits                 = 1
	kiboDefensePenetrationPercent = 12
	finisherToughnessRatio        = 0.242
	finisherContact               = 16
)

var (
	lostHPDamagePercent    = []float64{16, 20, 24, 28, 32}
	lostHPDamageCapPercent = []float64{244.3, 293.2, 366.5, 439.8, 488.6}
)

var initialCandidates = []string{
	zhuanzhu.ID, // 专注
	fenfa.ID,    // 奋发
}

var flashCandidates = []string{
	quanneng.ID,    // 全能
	wukongburu.ID,  // 无孔不入
	tufaqixiang.ID, // 突发奇想
	dalishi.ID,     // 大力士
	xingyun.ID,     // 幸运
	chaofan.ID,     // 超凡
}

// 突进首段有两次碰撞，之后按实际顺序结算三组跳劈。
var (
	spin  = combat.KiboHit{Percent: []float64{62.7, 75.2, 94, 112.8, 125.3}, ToughnessRatio: 0.062}
	slash = combat.KiboHit{Percent: []float64{81.4, 97.7, 122.2, 146.6, 162.9}, ToughnessRatio: 0.081}
	leap  = combat.KiboHit{Percent: []float64{122.2, 146.6, 183.2, 219.9, 244.3}, ToughnessRatio: 0.121}
	heavy = combat.KiboHit{Percent: []float64{162.9, 195.5, 244.3, 293.2, 325.8}, ToughnessRatio: 0.162}
)

var jointStrike = combat.NewKiboJointStrike("暗夜斩击", 50,
	combat.KiboHit{Frame: 40, Percent: []float64{251.1, 351.6, 452, 552.5, 652.9}},
)

var Definition = combat.NewKibo(combat.Gear{
	ID: "anyeshouwangzhe", Name: "暗夜守望者", Rarity: "4星",
	ActiveSkill: "暗影收割", CooldownMS: 24_000, JointStrike: jointStrike,
	KiboElement: "dark", KiboSecondary: "earth", CastDurationMS: combat.FramesMS(255),
	Signature: []combat.KiboHit{
		spin, spin, slash, spin, slash, heavy,
		slash, spin, leap,
		slash, spin, leap,
		slash, spin, heavy,
	},
	InitialCandidates: initialCandidates, FlashCandidates: flashCandidates,
	Traits: []string{"锋芒毕露"},
	Levels: combat.KiboLevels(combat.Stats{
		HP: 0.5678, Attack: 1.3548, Defense: 0.4788, BreakPower: 1, Overlimit: 0.5888, CritRate: 0.4072, CritDamage: 1.5,
		EnergyPerSecond: 0.1067, AutoEnergyRecharge: 0.0005, AttackEnergyRecharge: 0.0005,
	}),
	SourceBonuses: []combat.Stats{
		2: {HPFlat: 1600, AttackFlat: 50, DefenseFlat: 42},
		3: {HPFlat: 3200, AttackFlat: 100, DefenseFlat: 84, BreakPower: 3, Overlimit: 48, OverlimitCritRate: 0.05},
		4: {HPFlat: 6400, AttackFlat: 200, DefenseFlat: 168, BreakPower: 6, Overlimit: 96, OverlimitCritRate: 0.1},
		5: {HPFlat: 11200, AttackFlat: 350, DefenseFlat: 294, BreakPower: 9, Overlimit: 144, OverlimitCritRate: 0.152},
		6: {HPFlat: 13500, AttackFlat: 450, DefenseFlat: 338, BreakPower: 25, Overlimit: 336, OverlimitCritRate: 0.36},
	},
	Skills: map[string][]float64{
		"maxRushDarkDamagePercent":      {513.8, 616.5, 770.7, 924.8, 1027.5},
		"maxLeapDarkDamagePercent":      {266.3, 319.5, 399.4, 479.3, 532.5},
		"maxFinalDarkDamagePercent":     {307, 368.4, 460.5, 552.6, 614},
		"lostHPDamagePercent":           lostHPDamagePercent,
		"lostHPDamageCapPercent":        lostHPDamageCapPercent,
		"leapsBeforeFinal":              {leapsBeforeFinal},
		"darkMarksConsumed":             {darkMarksConsumed},
		"overlimitHits":                 {overlimitHits},
		"kiboDefensePenetrationPercent": {kiboDefensePenetrationPercent},
	},
}, newCard)
