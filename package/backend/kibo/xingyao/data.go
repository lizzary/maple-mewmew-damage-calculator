package xingyao

import (
	"maple/combat"
	"maple/kibo/factor/flash/chaofan"
	"maple/kibo/factor/flash/dalishi"
	"maple/kibo/factor/flash/quanneng"
	"maple/kibo/factor/flash/tufaqixiang"
	"maple/kibo/factor/flash/wukongburu"
	"maple/kibo/factor/flash/xingyun"
	"maple/kibo/factor/initial/lingli"
	"maple/kibo/factor/initial/yukuai"
)

const (
	jets                   = 8
	largeJets              = 3
	jetPulses              = 4
	waterMarksConsumed     = 1
	overlimitHits          = 1
	kiboWaterDamagePercent = 14
)

var initialCandidates = []string{
	lingli.ID, // 凌厉
	yukuai.ID, // 愉快
}

var flashCandidates = []string{
	quanneng.ID,    // 全能
	wukongburu.ID,  // 无孔不入
	tufaqixiang.ID, // 突发奇想
	dalishi.ID,     // 大力士
	xingyun.ID,     // 幸运
	chaofan.ID,     // 超凡
}

var waterDamagePerJetPercent = []float64{135.7, 162.9, 203.6, 244.3, 271.5}

var jointStrike = combat.NewKiboJointStrike("星尾击", 56,
	combat.KiboHit{Frame: 44, Percent: []float64{251.1, 351.6, 452, 552.5, 652.9}},
)

var Definition = combat.NewKibo(combat.Gear{
	ID: "xingyao", Name: "星鳐", Rarity: "4星",
	ActiveSkill: "水流激涌", CooldownMS: 24_000, JointStrike: jointStrike,
	KiboElement: "water", CastDurationMS: combat.FramesMS(152),
	// 扇形八道后，正面水柱先四次脉冲，再重击耗印，最后三段扫尾。
	Signature: []combat.KiboHit{
		{Count: jets + jetPulses, Percent: waterDamagePerJetPercent, ToughnessRatio: 0.135},
		{Percent: []float64{325.8, 390.9, 488.6, 586.4, 651.5}, ToughnessRatio: 0.323},
		{Count: largeJets, Percent: []float64{162.9, 195.5, 244.3, 293.2, 325.8}, ToughnessRatio: 0.162},
	},
	InitialCandidates: initialCandidates, FlashCandidates: flashCandidates,
	Traits: []string{"蓄水喉"},
	Levels: combat.KiboLevels(combat.Stats{
		HP: 0.8121, Attack: 1.0075, Defense: 1.0893, BreakPower: 1, Overlimit: 0.5888, CritRate: 0.2698, CritDamage: 1.5,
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
		"waterDamagePerJetPercent":      waterDamagePerJetPercent,
		"maxLargeJetWaterDamagePercent": {1357.3, 1629, 2035.9, 2443.2, 2714.9},
		"jets":                          {jets},
		"largeJets":                     {largeJets},
		"waterMarksConsumed":            {waterMarksConsumed},
		"overlimitHits":                 {overlimitHits},
		"kiboWaterDamagePercent":        {kiboWaterDamagePercent},
	},
}, newCard)
