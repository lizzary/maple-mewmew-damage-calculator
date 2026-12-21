package lanyinhua

import (
	"maple/combat"
	"maple/kibo/factor/flash/chaofan"
	"maple/kibo/factor/flash/gancuililuo"
	"maple/kibo/factor/flash/lingqiaoconghui"
	"maple/kibo/factor/flash/xingyun"
	"maple/kibo/factor/flash/xinjirufen"
	"maple/kibo/factor/initial/kailang"
	"maple/kibo/factor/initial/kaixinguo"
)

const (
	flowerOverlimitPercent  = 13
	flowerCritDamagePercent = -10
	baseWindDamagePercent   = 0.5
	ticks                   = 4
	tickMS                  = 2_000
	maxStacks               = 3
	durationMS              = 4_000
)

// 战斗表的三级上限为 377 基点，图鉴显示 3.8%。
var extraWindDamageCapPercent = []float64{2.5, 3, 3.77, 4.5, 5}

var extraWindDamagePer100OverlimitPercent = []float64{0.1333, 0.1667, 0.218, 0.2667, 0.3}

var initialCandidates = []string{
	kaixinguo.ID, // 开心果
	kailang.ID,   // 开朗
}

var flashCandidates = []string{
	gancuililuo.ID,     // 干脆利落
	lingqiaoconghui.ID, // 灵巧聪慧
	xinjirufen.ID,      // 心急如焚
	xingyun.ID,         // 幸运
	chaofan.ID,         // 超凡
}

var jointStrike = combat.NewKiboJointStrike("岚音突击", 40,
	combat.KiboHit{Frame: 40, Percent: []float64{251.1, 351.6, 452, 552.5, 652.9}},
)

var Definition = combat.NewKibo(combat.Gear{
	ID: "lanyinhua", Name: "岚音花", Rarity: "2星",
	ActiveSkill: "飞绒漫舞", CooldownMS: 24_000, JointStrike: jointStrike,
	KiboElement: "wind", CastDurationMS: combat.FramesMS(100),
	InitialCandidates: initialCandidates, FlashCandidates: flashCandidates,
	Traits: []string{"花灵"},
	Levels: combat.KiboLevels(combat.Stats{
		HP: 1.2501, Attack: 0.5304, Defense: 1.8329, BreakPower: 1, Overlimit: 0.4674, CritRate: 0.1225, CritDamage: 1.5,
		EnergyPerSecond: 0.1672, AutoEnergyRecharge: 0.0002, AttackEnergyRecharge: 0.0002,
	}),
	SourceBonuses: []combat.Stats{
		2: {HPFlat: 1600, AttackFlat: 50, DefenseFlat: 42},
		3: {HPFlat: 3200, AttackFlat: 100, DefenseFlat: 84, BreakPower: 3, CritRate: 0.0455},
		4: {HPFlat: 6400, AttackFlat: 200, DefenseFlat: 168, BreakPower: 6, CritRate: 0.091},
		5: {HPFlat: 11200, AttackFlat: 350, DefenseFlat: 294, BreakPower: 9, CritRate: 0.1375},
		6: {HPFlat: 13500, AttackFlat: 450, DefenseFlat: 338, BreakPower: 25, CritRate: 0.3375},
	},
	Skills: map[string][]float64{
		"baseWindDamagePercent":                 {baseWindDamagePercent},
		"extraWindDamagePer100OverlimitPercent": extraWindDamagePer100OverlimitPercent,
		"extraWindDamageCapPercent":             extraWindDamageCapPercent,
		"ticks":                                 {ticks},
		"tickMs":                                {tickMS},
		"maxStacks":                             {maxStacks},
		"durationMs":                            {durationMS},
		"kiboCritDamagePercent":                 {flowerCritDamagePercent},
		"overlimitPercent":                      {flowerOverlimitPercent},
	},
}, newCard)
