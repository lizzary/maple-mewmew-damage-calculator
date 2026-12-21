package keruixia

import (
	"maple/combat"
	"maple/kibo/factor/flash/chaofan"
	"maple/kibo/factor/flash/dalishi"
	"maple/kibo/factor/flash/gancuililuo"
	"maple/kibo/factor/flash/tufaqixiang"
	"maple/kibo/factor/flash/yuanqimanman"
	"maple/kibo/factor/initial/fengsuirenxin"
)

const (
	growthTickMS         = 1000
	growthPerTickPercent = 0.6
	growthCapPercent     = 24
	baseAttackPercent    = 1.5
	baseDefensePercent   = 3.6
	tickMS               = 500
	ticks                = 15
)

var (
	extraAttackCap  = []float64{7.5, 9, 11.3, 13.5, 15}
	extraDefenseCap = []float64{18, 21.6, 27, 32.4, 36}
)

var attackPer1000HP = []float64{0.171, 0.214, 0.280, 0.343, 0.386}

var defensePer1000HP = []float64{0.411, 0.514, 0.669, 0.823, 0.926}

var healPercent = []float64{.5, .6, .8, 1, 1.1}

var initialCandidates = []string{
	fengsuirenxin.ID, // 丰穗仁心
}

var flashCandidates = []string{
	yuanqimanman.ID, // 元气满满
	gancuililuo.ID,  // 干脆利落
	tufaqixiang.ID,  // 突发奇想
	dalishi.ID,      // 大力士
	chaofan.ID,      // 超凡
}

var jointStrike = combat.NewKiboJointStrike("丰收之力", 40,
	combat.KiboHit{Frame: 40, Element: "light", Percent: []float64{251.1, 351.6, 452, 552.5, 652.9}},
)

var Definition = combat.NewKibo(combat.Gear{
	ID: "keruixia", Name: "柯瑞夏", Rarity: "8星",
	ActiveSkill: "丰收领域", CooldownMS: 24_000, JointStrike: jointStrike,
	KiboElement: "wood", KiboSecondary: "light", CastDurationMS: combat.FramesMS(830),
	// 丰收领域的主轨为 830 帧，开场前 99 帧停表。治疗元素不产生伤害和削韧。
	TimeStop:          combat.StopMS(combat.FramesMS(99)),
	InitialCandidates: initialCandidates, FlashCandidates: flashCandidates,
	Traits: []string{"黄金永恒", "光合叶片"},
	Levels: combat.KiboLevels(combat.Stats{
		HP: 1.4471, Attack: 0.7009, Defense: 2.1802, BreakPower: 1, Overlimit: 0.594, CritRate: 0.1454, CritDamage: 1.5,
		EnergyPerSecond: 0.2125, AutoEnergyRecharge: 0.0007, AttackEnergyRecharge: 0.0007,
	}),
	SourceBonuses: []combat.Stats{
		2: {HPFlat: 1600, AttackFlat: 50, DefenseFlat: 42},
		3: {HPFlat: 3200, AttackFlat: 100, DefenseFlat: 84, BreakPower: 3, Overlimit: 48, OverlimitCritRate: 0.05},
		4: {HPFlat: 6400, AttackFlat: 200, DefenseFlat: 168, BreakPower: 6, Overlimit: 96, OverlimitCritRate: 0.1},
		5: {HPFlat: 11200, AttackFlat: 350, DefenseFlat: 294, BreakPower: 9, Overlimit: 144, OverlimitCritRate: 0.152},
		6: {HPFlat: 13500, AttackFlat: 450, DefenseFlat: 338, BreakPower: 25, Overlimit: 336, OverlimitCritRate: 0.36},
	},
	Skills: map[string][]float64{
		"baseAttackPercent":            {baseAttackPercent},
		"extraAttackCapPercent":        extraAttackCap,
		"extraAttackPer1000HPPercent":  attackPer1000HP,
		"baseDefensePercent":           {baseDefensePercent},
		"extraDefenseCapPercent":       extraDefenseCap,
		"extraDefensePer1000HPPercent": defensePer1000HP,
		"healKiboMaxHPPercentPerTick":  healPercent,
		"reviveKiboBaseHPPercent":      {30},
		"selfGrowthPercentPerSecond":   {growthPerTickPercent},
		"selfGrowthCapPercent":         {growthCapPercent},
	},
}, newCard)
