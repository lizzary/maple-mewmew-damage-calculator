package liuguangjinmiexingmiao

import (
	"maple/combat"
	"maple/kibo/factor/flash/chaofan"
	"maple/kibo/factor/flash/gancuililuo"
	"maple/kibo/factor/flash/lingqiaoconghui"
	"maple/kibo/factor/flash/xingyun"
	"maple/kibo/factor/flash/xinjirufen"
	"maple/kibo/factor/initial/lingli"
)

const (
	maxStacks               = 10
	durationMS              = 16000
	defenseReductionPercent = 1.6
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
)

var initialCandidates = []string{
	lingli.ID, // 凌厉
}

var flashCandidates = []string{
	gancuililuo.ID,     // 干脆利落
	lingqiaoconghui.ID, // 灵巧聪慧
	xinjirufen.ID,      // 心急如焚
	xingyun.ID,         // 幸运
	chaofan.ID,         // 超凡
}

var boltDamage = []float64{44.6, 53.5, 66.9, 80.3, 89.2}
var finalBoltDamage = []float64{141.6, 170, 212.5, 255, 283.3}

var jointStrike = combat.NewKiboJointStrike("烬灭星喵", 50,
	combat.KiboHit{Frame: 40, Percent: []float64{251.1, 351.6, 452, 552.5, 652.9}},
)

var Definition = combat.NewKibo(combat.Gear{
	ID: "liuguangjinmiexingmiao", Name: "流光烬灭星喵", Rarity: "4星",
	ActiveSkill: "流光烬灭", CooldownMS: 18_000, JointStrike: jointStrike,
	KiboElement: "dark", KiboSecondary: "fire",
	CastDurationMS: combat.FramesMS(baseFrames),
	Signature: []combat.KiboHit{
		{Name: boltName, Count: baseBoltCount, Percent: boltDamage, ToughnessRatio: 0.057},
		{Name: finalBoltName, Percent: finalBoltDamage, ToughnessRatio: 0.182},
	},
	InitialCandidates: initialCandidates, FlashCandidates: flashCandidates,
	Traits: []string{"星光"},
	Levels: combat.KiboLevels(combat.Stats{
		HP: 0.7685, Attack: 1.2246, Defense: 1.1765, BreakPower: 1, Overlimit: 0.5224, CritRate: 0.3042, CritDamage: 1.5,
		EnergyPerSecond: 0.1869, AutoEnergyRecharge: 0, AttackEnergyRecharge: 0,
	}),
	SourceBonuses: []combat.Stats{
		2: {HPFlat: 1600, AttackFlat: 50, DefenseFlat: 42},
		3: {HPFlat: 3200, AttackFlat: 100, DefenseFlat: 84, BreakPower: 3, CritRate: 0.0455},
		4: {HPFlat: 6400, AttackFlat: 200, DefenseFlat: 168, BreakPower: 6, CritRate: 0.091},
		5: {HPFlat: 11200, AttackFlat: 350, DefenseFlat: 294, BreakPower: 9, CritRate: 0.1375},
		6: {HPFlat: 13500, AttackFlat: 450, DefenseFlat: 338, BreakPower: 25, CritRate: 0.3375},
	},
	Skills: map[string][]float64{
		"boltDamagePercent":               boltDamage,
		"finalBoltDamagePercent":          finalBoltDamage,
		"starlightPeriodMs":               {starlightPeriodMS},
		"extraFramesPerStack":             {extraFramesPerStack},
		"durationMs":                      {durationMS},
		"defenseReductionPerStackPercent": {defenseReductionPercent},
		"maxEmberStacks":                  {maxStacks},
		"baseBoltCount":                   {baseBoltCount},
		"extraBoltsPerStack":              {extraBoltsPerStack},
		"maxStarlightStacks":              {maxStarlightStacks},
	},
}, newCard)
