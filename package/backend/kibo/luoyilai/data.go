package luoyilai

import (
	"maple/combat"
	"maple/kibo/factor/flash/chaofan"
	"maple/kibo/factor/flash/dalishi"
	"maple/kibo/factor/flash/quanneng"
	"maple/kibo/factor/flash/tufaqixiang"
	"maple/kibo/factor/flash/wukongburu"
	"maple/kibo/factor/flash/xingyun"
	"maple/kibo/factor/initial/danshi"
)

const (
	vulnerabilityPerHitPercent = 1.4
	maxStacks                  = 10
	durationMS                 = 24000
)

var initialCandidates = []string{
	danshi.ID, // 胆识
}

var flashCandidates = []string{
	quanneng.ID,    // 全能
	wukongburu.ID,  // 无孔不入
	tufaqixiang.ID, // 突发奇想
	dalishi.ID,     // 大力士
	xingyun.ID,     // 幸运
	chaofan.ID,     // 超凡
}

var jointStrike = combat.NewKiboJointStrike("闪光一击", 40,
	combat.KiboHit{Frame: 40, Percent: []float64{251.1, 351.6, 452, 552.5, 652.9}},
)

var Definition = combat.NewKibo(combat.Gear{
	ID: "luoyilai", Name: "洛伊莱", Rarity: "5星",
	ActiveSkill: "光耀连袭", CooldownMS: 24_000, JointStrike: jointStrike,
	KiboElement: "light", CastDurationMS: combat.FramesMS(298),
	// 起手两次直击和末段各由主轨判定，中间的贯穿光束按五档总倍率反推均为 40 段。
	Signature: []combat.KiboHit{
		{Count: 2, Percent: []float64{20.6, 24.7, 30.9, 37.1, 41.2}, ToughnessRatio: 0.081},
		{Count: 40, Percent: []float64{8.2, 9.9, 12.4, 14.8, 16.5}, ToughnessRatio: 0.032},
		// 500309050 deals light damage but carries tag 31 instead of 38.
		{Percent: []float64{41.2, 49.4, 61.8, 74.2, 82.4}, ToughnessRatio: 0.162, NoElementTag: true},
	},
	InitialCandidates: initialCandidates, FlashCandidates: flashCandidates,
	Traits: []string{"神圣惩戒"},
	Levels: combat.KiboLevels(combat.Stats{
		HP: 0.631, Attack: 1.4056, Defense: 0.6876, BreakPower: 1, Overlimit: 0.6198, CritRate: 0.4225, CritDamage: 1.5,
		EnergyPerSecond: 0.1967, AutoEnergyRecharge: 0.0005, AttackEnergyRecharge: 0.0005,
	}),
	SourceBonuses: []combat.Stats{
		2: {HPFlat: 1600, AttackFlat: 50, DefenseFlat: 42},
		3: {HPFlat: 3200, AttackFlat: 100, DefenseFlat: 84, BreakPower: 3, CritRate: 0.0455},
		4: {HPFlat: 6400, AttackFlat: 200, DefenseFlat: 168, BreakPower: 6, CritRate: 0.091},
		5: {HPFlat: 11200, AttackFlat: 350, DefenseFlat: 294, BreakPower: 9, CritRate: 0.1375},
		6: {HPFlat: 13500, AttackFlat: 450, DefenseFlat: 338, BreakPower: 25, CritRate: 0.3375},
	},
	Skills: map[string][]float64{
		"maxLightDamagePercent":           {410.4, 494.8, 619.6, 740.4, 824.8},
		"lightVulnerabilityPerHitPercent": {vulnerabilityPerHitPercent},
		"maxVulnerabilityStacks":          {maxStacks},
	},
}, newCard)
