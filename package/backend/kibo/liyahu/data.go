package liyahu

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

const brokenCritDamagePercent = 32
const critPercent = 2.5

const buffDurationMS = 16000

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

var jointStrike = combat.NewKiboJointStrike("利牙击", 56,
	combat.KiboHit{Frame: 40, Percent: []float64{251.1, 351.6, 452, 552.5, 652.9}},
)

var Definition = combat.NewKibo(combat.Gear{
	ID: "liyahu", Name: "利牙虎", Rarity: "5星",
	ActiveSkill: "冰牙横扫", CooldownMS: 18_000, JointStrike: jointStrike,
	KiboElement: "ice", CastDurationMS: combat.FramesMS(382),
	Signature: []combat.KiboHit{
		{Name: "冰牙横扫·右斩", Count: 2, Percent: []float64{85, 102, 127.5, 153, 170}, ToughnessRatio: 0.091},
		{Name: "冰牙横扫·左斩", Count: 2, Percent: []float64{113.4, 136, 170, 204, 226.7}, ToughnessRatio: 0.121},
		{Name: "冰牙横扫·冰牙", Count: 2, Percent: []float64{141.7, 170, 212.5, 255, 283.4}, ToughnessRatio: 0.151},
		{Name: "冰牙横扫·冰面破碎", Count: 6, Percent: []float64{75.6, 90.7, 113.3, 136, 151.1}, ToughnessRatio: 0.081},
	},
	InitialCandidates: initialCandidates, FlashCandidates: flashCandidates,
	Traits: []string{"獠牙"},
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
		"maxSweepDamagePercent":       {1133.8, 1360.2, 1699.8, 2040, 2266.8},
		"selfCritRatePercent":         {critPercent},
		"selfBrokenCritDamagePercent": {brokenCritDamagePercent},
	},
}, newCard)
