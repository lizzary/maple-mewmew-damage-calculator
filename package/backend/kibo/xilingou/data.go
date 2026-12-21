package xilingou

import (
	"maple/combat"
	"maple/kibo/factor/flash/chaofan"
	"maple/kibo/factor/flash/dalishi"
	"maple/kibo/factor/flash/gancuililuo"
	"maple/kibo/factor/flash/tufaqixiang"
	"maple/kibo/factor/flash/yuanqimanman"
	"maple/kibo/factor/initial/buqubunao"
	"maple/kibo/factor/initial/jianren"
)

const (
	healingReceivedPercent = 4
	waterMarks             = 1
	ticks                  = 5
	tickMS                 = 2_000
	durationMS             = 16_000
	cleanseIntervalMS      = 20_000
	cleanseCount           = 1
)

var healPerTickMaxHPPercent = []float64{0.7, 0.8, 1, 1.2, 1.4}

var initialHealMaxHPPercent = []float64{3.4, 4.1, 5.1, 6.1, 6.8}

var initialCandidates = []string{
	jianren.ID,   // 坚韧
	buqubunao.ID, // 不屈不挠
}

var flashCandidates = []string{
	yuanqimanman.ID, // 元气满满
	gancuililuo.ID,  // 干脆利落
	tufaqixiang.ID,  // 突发奇想
	dalishi.ID,      // 大力士
	chaofan.ID,      // 超凡
}

// 汐灵水球在第 39 帧发射，忽略飞行时间。
var jointStrike = combat.NewKiboJointStrike("汐灵水球", 40,
	combat.KiboHit{Frame: 39, Percent: []float64{251.1, 351.6, 452, 552.5, 652.9}},
)

var Definition = combat.NewKibo(combat.Gear{
	ID: "xilingou", Name: "汐灵偶", Rarity: "1星",
	ActiveSkill: "潮汐涟漪", CooldownMS: 24_000, JointStrike: jointStrike,
	KiboElement: "water", CastDurationMS: combat.FramesMS(98),
	InitialCandidates: initialCandidates, FlashCandidates: flashCandidates,
	Traits: []string{"自清洁"},
	Levels: combat.KiboLevels(combat.Stats{
		HP: 1.1283, Attack: 0.5667, Defense: 1.4681, BreakPower: 1, Overlimit: 0.4399, CritRate: 0.1176, CritDamage: 1.5,
		EnergyPerSecond: 0.0899, AutoEnergyRecharge: 0.0002, AttackEnergyRecharge: 0.0002,
	}),
	SourceBonuses: []combat.Stats{
		2: {HPFlat: 1600, AttackFlat: 50, DefenseFlat: 42},
		3: {HPFlat: 3200, AttackFlat: 100, DefenseFlat: 84, BreakPower: 3, Overlimit: 48, OverlimitCritRate: 0.05},
		4: {HPFlat: 6400, AttackFlat: 200, DefenseFlat: 168, BreakPower: 6, Overlimit: 96, OverlimitCritRate: 0.1},
		5: {HPFlat: 11200, AttackFlat: 350, DefenseFlat: 294, BreakPower: 9, Overlimit: 144, OverlimitCritRate: 0.152},
		6: {HPFlat: 13500, AttackFlat: 450, DefenseFlat: 338, BreakPower: 25, Overlimit: 336, OverlimitCritRate: 0.36},
	},
	Skills: map[string][]float64{
		"initialHealMaxHPPercent": initialHealMaxHPPercent,
		"healPerTickMaxHPPercent": healPerTickMaxHPPercent,
		"healingReceivedPercent":  {healingReceivedPercent},
		"waterMarks":              {waterMarks},
		"ticks":                   {ticks},
		"tickMs":                  {tickMS},
		"durationMs":              {durationMS},
		"cleanseIntervalMs":       {cleanseIntervalMS},
		"cleanseCount":            {cleanseCount},
	},
}, newCard)
