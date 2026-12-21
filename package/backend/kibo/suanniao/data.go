package suanniao

import (
	"maple/combat"
	"maple/kibo/factor/flash/chaofan"
	"maple/kibo/factor/flash/gancuililuo"
	"maple/kibo/factor/flash/lingqiaoconghui"
	"maple/kibo/factor/flash/quanneng"
	"maple/kibo/factor/flash/wukongburu"
	"maple/kibo/factor/flash/xinjirufen"
	"maple/kibo/factor/initial/liluo"
	"maple/kibo/factor/initial/wusi"
)

const (
	vulnerabilityPercent            = 2
	breakEfficiencyPercent          = 7.5
	jumpsBeforeFinal                = 2
	smokeDurationMS                 = 5_000
	smokeRepeatMS                   = 800
	smokeEffectMS                   = 1_000
	poisonChancePercent             = 15
	poisonCooldownMS                = 500
	poisonDamagePerTickPercent      = 0.4
	poisonDefensePenetrationPercent = 100
	poisonTickMS                    = 1_000
	poisonMaxStacks                 = 9
	poisonDurationMS                = 30_000
)

var extraBreakCapPercent = []float64{37.5, 45, 56.3, 67.5, 75}

var extraBreakPer100BreakPowerPercent = []float64{2.5, 3.125, 4.0667, 5, 5.625}

var initialCandidates = []string{
	liluo.ID, // 利落
	wusi.ID,  // 无私
}

var flashCandidates = []string{
	gancuililuo.ID,     // 干脆利落
	wukongburu.ID,      // 无孔不入
	lingqiaoconghui.ID, // 灵巧聪慧
	quanneng.ID,        // 全能
	xinjirufen.ID,      // 心急如焚
	chaofan.ID,         // 超凡
}

var jointStrike = combat.NewKiboJointStrike("蒜鸟蒜鸟", 40,
	combat.KiboHit{Frame: 40, Percent: []float64{251.1, 351.6, 452, 552.5, 652.9}},
)

var woodDamagePerJumpPercent = []float64{83.1, 99.7, 124.6, 149.5, 166.1}
var heavyJumpPercent = []float64{110.8, 132.9, 166.1, 199.4, 221.5}

var Definition = combat.NewKibo(combat.Gear{
	ID: "suanniao", Name: "蒜鸟", Rarity: "3星",
	ActiveSkill: "充分入味", CooldownMS: 18_000, JointStrike: jointStrike,
	KiboElement: "wood", CastDurationMS: combat.FramesMS(386),
	// 图鉴将高倍率标作末次砸地，实际主轨在第 128、181、235 帧依次使用普通、重砸、普通。
	Signature: []combat.KiboHit{
		{Percent: woodDamagePerJumpPercent, ToughnessRatio: .101},
		{Percent: heavyJumpPercent, ToughnessRatio: .135},
		{Percent: woodDamagePerJumpPercent, ToughnessRatio: .101},
	},
	InitialCandidates: initialCandidates, FlashCandidates: flashCandidates,
	Traits: []string{"植物毒素"},
	Levels: combat.KiboLevels(combat.Stats{
		HP: 0.7185, Attack: 0.8862, Defense: 0.8667, BreakPower: 2, Overlimit: 0.5578, CritRate: 0.2267, CritDamage: 1.5,
		EnergyPerSecond: 0.1011, AutoEnergyRecharge: 0.0003, AttackEnergyRecharge: 0.0003,
	}),
	SourceBonuses: []combat.Stats{
		2: {HPFlat: 1600, AttackFlat: 50, DefenseFlat: 42},
		3: {HPFlat: 3200, AttackFlat: 100, DefenseFlat: 84, BreakPower: 3, CritRate: 0.0455},
		4: {HPFlat: 6400, AttackFlat: 200, DefenseFlat: 168, BreakPower: 6, CritRate: 0.091},
		5: {HPFlat: 11200, AttackFlat: 350, DefenseFlat: 294, BreakPower: 9, CritRate: 0.1375},
		6: {HPFlat: 13500, AttackFlat: 450, DefenseFlat: 338, BreakPower: 25, CritRate: 0.3375},
	},
	Skills: map[string][]float64{
		"woodDamagePerJumpPercent":          woodDamagePerJumpPercent,
		"finalWoodDamagePercent":            heavyJumpPercent,
		"vulnerabilityPercent":              {vulnerabilityPercent},
		"breakEfficiencyPercent":            {breakEfficiencyPercent},
		"extraBreakPer100BreakPowerPercent": extraBreakPer100BreakPowerPercent,
		"extraBreakCapPercent":              extraBreakCapPercent,
		"jumpsBeforeFinal":                  {jumpsBeforeFinal},
		"smokeDurationMs":                   {smokeDurationMS},
		"poisonChancePercent":               {poisonChancePercent},
		"poisonDamagePerTickPercent":        {poisonDamagePerTickPercent},
		"poisonDefensePenetrationPercent":   {poisonDefensePenetrationPercent},
		"poisonTickMs":                      {poisonTickMS},
		"poisonMaxStacks":                   {poisonMaxStacks},
		"poisonDurationMs":                  {poisonDurationMS},
	},
}, newCard)
