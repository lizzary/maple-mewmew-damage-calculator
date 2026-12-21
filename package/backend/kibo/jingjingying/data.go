package jingjingying

import (
	"maple/combat"
	"maple/kibo/factor/flash/chaofan"
	"maple/kibo/factor/flash/dalishi"
	"maple/kibo/factor/flash/gancuililuo"
	"maple/kibo/factor/flash/tufaqixiang"
	"maple/kibo/factor/flash/yuanqimanman"
	"maple/kibo/factor/initial/boai"
	"maple/kibo/factor/initial/wenrou"
)

var healKiboMaxHPPercentPerTick = []float64{.3, .3, .4, .5, .6}

var finalHealKiboMaxHPPercent = []float64{.5, .6, .7, .9, 1}

const (
	shieldKiboMaxHPPercent     = 5
	traitHealKiboAttackPercent = 27
	shieldDurationMS           = 10_000
	lightMarks                 = 1
	ticks                      = 4
	tickMS                     = 1_000
)

var initialCandidates = []string{
	wenrou.ID, // 温柔
	boai.ID,   // 博爱
}

var flashCandidates = []string{
	yuanqimanman.ID, // 元气满满
	gancuililuo.ID,  // 干脆利落
	tufaqixiang.ID,  // 突发奇想
	dalishi.ID,      // 大力士
	chaofan.ID,      // 超凡
}

var jointStrike = combat.NewKiboJointStrike("晶萤击", 40,
	combat.KiboHit{Frame: 40, Percent: []float64{251.1, 351.6, 452, 552.5, 652.9}},
)

var Definition = combat.NewKibo(combat.Gear{
	ID: "jingjingying", Name: "晶晶萤", Rarity: "3星",
	ActiveSkill: "晶萤之舞", CooldownMS: 24_000, JointStrike: jointStrike,
	KiboElement: "light", CastDurationMS: combat.FramesMS(430),
	InitialCandidates: initialCandidates, FlashCandidates: flashCandidates,
	Traits: []string{"治愈微光"},
	Levels: combat.KiboLevels(combat.Stats{
		HP: 1.0226, Attack: 0.9071, Defense: 1.4037, BreakPower: 1, Overlimit: 0.4949, CritRate: 0.1606, CritDamage: 1.5,
		EnergyPerSecond: 0.1011, AutoEnergyRecharge: 0.0004, AttackEnergyRecharge: 0.0004,
	}),
	SourceBonuses: []combat.Stats{
		2: {HPFlat: 1600, AttackFlat: 50, DefenseFlat: 42},
		3: {HPFlat: 3200, AttackFlat: 100, DefenseFlat: 84, BreakPower: 3, CritRate: 0.0455},
		4: {HPFlat: 6400, AttackFlat: 200, DefenseFlat: 168, BreakPower: 6, CritRate: 0.091},
		5: {HPFlat: 11200, AttackFlat: 350, DefenseFlat: 294, BreakPower: 9, CritRate: 0.1375},
		6: {HPFlat: 13500, AttackFlat: 450, DefenseFlat: 338, BreakPower: 25, CritRate: 0.3375},
	},
	Skills: map[string][]float64{
		"shieldKiboMaxHPPercent":      {shieldKiboMaxHPPercent},
		"shieldDurationMs":            {shieldDurationMS},
		"lightMarks":                  {lightMarks},
		"ticks":                       {ticks},
		"tickMs":                      {tickMS},
		"healKiboMaxHPPercentPerTick": healKiboMaxHPPercentPerTick,
		"finalHealKiboMaxHPPercent":   finalHealKiboMaxHPPercent,
		"traitHealKiboAttackPercent":  {traitHealKiboAttackPercent},
	},
}, newCard)
