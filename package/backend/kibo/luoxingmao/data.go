package luoxingmao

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
	starlightPeriodMS   = 20_000
	baseFrames          = 315
	extraFramesPerStack = 55
	baseBoltCount       = 6
	extraBoltsPerStack  = 6
	maxStarlightStacks  = 2
	boltName            = "星光弹"
	finalBoltName       = "璀璨光弹"
	lightMarksConsumed  = 1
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

var boltDamage = []float64{40.7, 48.9, 61.1, 73.3, 81.4}
var finalBoltDamage = []float64{488.6, 586.4, 733, 879.6, 977.3}

var jointStrike = combat.NewKiboJointStrike("落星爪击", 50,
	combat.KiboHit{Frame: 40, Percent: []float64{251.1, 351.6, 452, 552.5, 652.9}},
)

var Definition = combat.NewKibo(combat.Gear{
	ID: "luoxingmao", Name: "落星猫", Rarity: "4星",
	ActiveSkill: "星光璀璨", CooldownMS: 18_000, JointStrike: jointStrike,
	KiboElement:    "light",
	CastDurationMS: combat.FramesMS(baseFrames),
	Signature: []combat.KiboHit{
		{Name: boltName, Count: baseBoltCount, Percent: boltDamage, ToughnessRatio: 0.04},
		{Name: finalBoltName, Percent: finalBoltDamage, ToughnessRatio: 0.485},
	},
	InitialCandidates: initialCandidates, FlashCandidates: flashCandidates,
	Traits: []string{"星光"},
	Levels: combat.KiboLevels(combat.Stats{
		HP: 0.5678, Attack: 1.3548, Defense: 0.4788, BreakPower: 1, Overlimit: 0.5888, CritRate: 0.4072, CritDamage: 1.5,
		EnergyPerSecond: 0.1067, AutoEnergyRecharge: 0, AttackEnergyRecharge: 0,
	}),
	SourceBonuses: []combat.Stats{
		2: {HPFlat: 1600, AttackFlat: 50, DefenseFlat: 42},
		3: {HPFlat: 3200, AttackFlat: 100, DefenseFlat: 84, BreakPower: 3, Overlimit: 48, OverlimitCritRate: 0.05},
		4: {HPFlat: 6400, AttackFlat: 200, DefenseFlat: 168, BreakPower: 6, Overlimit: 96, OverlimitCritRate: 0.1},
		5: {HPFlat: 11200, AttackFlat: 350, DefenseFlat: 294, BreakPower: 9, Overlimit: 144, OverlimitCritRate: 0.152},
		6: {HPFlat: 13500, AttackFlat: 450, DefenseFlat: 338, BreakPower: 25, Overlimit: 336, OverlimitCritRate: 0.36},
	},
	Skills: map[string][]float64{
		"boltDamagePercent":      boltDamage,
		"finalBoltDamagePercent": finalBoltDamage,
		"starlightPeriodMs":      {starlightPeriodMS},
		"extraFramesPerStack":    {extraFramesPerStack},
		"lightMarksConsumed":     {lightMarksConsumed},
		"baseBoltCount":          {baseBoltCount},
		"extraBoltsPerStack":     {extraBoltsPerStack},
		"maxStarlightStacks":     {maxStarlightStacks},
	},
}, newCard)
