package rongyanqiu

import (
	"maple/combat"
	"maple/kibo/factor/flash/chaofan"
	"maple/kibo/factor/flash/gancuililuo"
	"maple/kibo/factor/flash/lingqiaoconghui"
	"maple/kibo/factor/flash/xingyun"
	"maple/kibo/factor/flash/xinjirufen"
	"maple/kibo/factor/initial/laladui"
	"maple/kibo/factor/initial/xietiao"
)

const (
	baseDefensePercent       = 3.6
	hits                     = 3
	durationMS               = 16_000
	fieldDurationMS          = 10_000
	fieldTickMS              = 1_000
	kiboDefensePercent       = 18
	burnChancePercent        = 10
	burnDamagePerTickPercent = 4
	burnTickMS               = 1_000
	burnDurationMS           = 16_000
)

var extraDefenseCapPercent = []float64{18, 21.6, 27, 32.4, 36}

var extraDefensePer100DefensePercent = []float64{1.8, 2.25, 2.925, 3.6, 4.05}

var initialCandidates = []string{
	xietiao.ID, // 协调
	laladui.ID, // 啦啦队
}

var flashCandidates = []string{
	gancuililuo.ID,     // 干脆利落
	lingqiaoconghui.ID, // 灵巧聪慧
	xinjirufen.ID,      // 心急如焚
	xingyun.ID,         // 幸运
	chaofan.ID,         // 超凡
}

var jointStrike = combat.NewKiboJointStrike("熔岩撞击", 40,
	combat.KiboHit{Frame: 40, Percent: []float64{251.1, 351.6, 452, 552.5, 652.9}},
)

var fireDamagePerHitPercent = []float64{139.4, 167.3, 209.1, 250.9, 278.8}
var fireDamagePerTickPercent = []float64{69.7, 83.6, 104.5, 125.4, 139.4}

var Definition = combat.NewKibo(combat.Gear{
	ID: "rongyanqiu", Name: "熔岩犰", Rarity: "4星",
	ActiveSkill: "炽火陨星", CooldownMS: 18_000, JointStrike: jointStrike,
	KiboElement: "fire", KiboSecondary: "earth", CastDurationMS: combat.FramesMS(144),
	// 三段砸击和场地全程接触的十次火伤统一在收招时结算，场地不另挂燃烧。
	Signature: []combat.KiboHit{
		{Count: hits, Percent: fireDamagePerHitPercent, ToughnessRatio: 0.162},
		{Count: fieldDurationMS / fieldTickMS, Percent: fireDamagePerTickPercent, ToughnessRatio: 0.081},
	},
	OrdinarySkills: []combat.KiboSkillTiming{
		{Frames: 127, CooldownMS: 17_000, Priority: 3, GCDMS: 2_000, SelfGroup: 3, SelfMS: 13_000, PublicMS: 2_000}, // 501023
		{Frames: 101, CooldownMS: 10_000, Priority: 2, GCDMS: 2_000, SelfGroup: 2, SelfMS: 10_000, PublicMS: 2_000}, // 506032
	},
	InitialCandidates: initialCandidates, FlashCandidates: flashCandidates,
	Traits: []string{"燃火外壳"},
	Levels: combat.KiboLevels(combat.Stats{
		HP: 1.1612, Attack: 0.5735, Defense: 2.4192, BreakPower: 1, Overlimit: 0.5224, CritRate: 0.1325, CritDamage: 1.5,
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
		"fireDamagePerHitPercent":          fireDamagePerHitPercent,
		"baseDefensePercent":               {baseDefensePercent},
		"extraDefensePer100DefensePercent": extraDefensePer100DefensePercent,
		"extraDefenseCapPercent":           extraDefenseCapPercent,
		"fireDamagePerTickPercent":         fireDamagePerTickPercent,
		"hits":                             {hits},
		"durationMs":                       {durationMS},
		"fieldDurationMs":                  {fieldDurationMS},
		"fieldTickMs":                      {fieldTickMS},
		"kiboDefensePercent":               {kiboDefensePercent},
		"burnChancePercent":                {burnChancePercent},
		"burnDamagePerTickPercent":         {burnDamagePerTickPercent},
		"burnTickMs":                       {burnTickMS},
		"burnDurationMs":                   {burnDurationMS},
	},
}, newCard)
