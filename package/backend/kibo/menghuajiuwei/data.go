package menghuajiuwei

import (
	"maple/combat"
	"maple/kibo/factor/flash/chaofan"
	"maple/kibo/factor/flash/gancuililuo"
	"maple/kibo/factor/flash/lingqiaoconghui"
	"maple/kibo/factor/flash/xingyun"
	"maple/kibo/factor/flash/xinjirufen"
	"maple/kibo/factor/initial/chiyang"
)

const (
	burnPercent           = 4
	burnChancePercent     = 10
	burnDurationMS        = 16_000
	signatureBonds        = 3
	enhancedFrames        = 356
	maxBonds              = 9
	baseFirePercent       = .3
	firePer100            = .18
	extraFireCapPercent   = 3
	fullBondsBonusPercent = 5
	bondDurationMS        = 16000
)

var initialCandidates = []string{
	chiyang.ID, // 炽阳
}

var flashCandidates = []string{
	gancuililuo.ID,     // 干脆利落
	lingqiaoconghui.ID, // 灵巧聪慧
	xinjirufen.ID,      // 心急如焚
	xingyun.ID,         // 幸运
	chaofan.ID,         // 超凡
}

var flameDamagePercent = []float64{180.9, 217.1, 271.4, 325.7, 361.8}
var empoweredFlameDamagePercent = []float64{251.3, 301.5, 376.9, 452.3, 502.6}
var enhancedFlame = combat.KiboHit{Name: "绯霞炽炎·强化灵狐火焰", Count: 3, Percent: empoweredFlameDamagePercent, ToughnessRatio: 0.202}

var jointStrike = combat.NewKiboJointStrike("九尾击打", 56,
	combat.KiboHit{Frame: 40, Percent: []float64{251.1, 351.6, 452, 552.5, 652.9}},
)

var Definition = combat.NewKibo(combat.Gear{
	ID: "menghuajiuwei", Name: "梦华九尾", Rarity: "6星",
	ActiveSkill: "绯霞炽炎", CooldownMS: 18_000, JointStrike: jointStrike,
	KiboElement: "fire", KiboSecondary: "wind", CastDurationMS: combat.FramesMS(332),
	Signature: []combat.KiboHit{
		{Name: "绯霞炽炎·火焰", Count: 9, Percent: flameDamagePercent, ToughnessRatio: 0.108},
	},
	OrdinarySkills: []combat.KiboSkillTiming{
		{Frames: 110, CooldownMS: 4_000, Priority: 1, GCDMS: 2_000, SelfGroup: 1, SelfMS: 3_000, PublicMS: 2_000},   // 501004
		{Frames: 195, CooldownMS: 17_000, Priority: 3, GCDMS: 2_000, SelfGroup: 3, SelfMS: 17_000, PublicMS: 2_000}, // 504083
	},
	InitialCandidates: initialCandidates, FlashCandidates: flashCandidates,
	Traits: []string{"引火体质", "缘聚"},
	Levels: combat.KiboLevels(combat.Stats{
		HP: 1.1175, Attack: 0.9366, Defense: 1.9562, BreakPower: 1.5, Overlimit: 0.5719, CritRate: 0.1781, CritDamage: 1.5,
		EnergyPerSecond: 0.2046, AutoEnergyRecharge: 0.0005, AttackEnergyRecharge: 0.0005,
	}),
	SourceBonuses: []combat.Stats{
		2: {HPFlat: 1600, AttackFlat: 50, DefenseFlat: 42},
		3: {HPFlat: 3200, AttackFlat: 100, DefenseFlat: 84, BreakPower: 3, Overlimit: 48, OverlimitCritRate: 0.05},
		4: {HPFlat: 6400, AttackFlat: 200, DefenseFlat: 168, BreakPower: 6, Overlimit: 96, OverlimitCritRate: 0.1},
		5: {HPFlat: 11200, AttackFlat: 350, DefenseFlat: 294, BreakPower: 9, Overlimit: 144, OverlimitCritRate: 0.152},
		6: {HPFlat: 13500, AttackFlat: 450, DefenseFlat: 338, BreakPower: 25, Overlimit: 336, OverlimitCritRate: 0.36},
	},
	Skills: map[string][]float64{
		"flameDamagePercent":              flameDamagePercent,
		"empoweredFlameDamagePercent":     empoweredFlameDamagePercent,
		"baseFireDamagePerBondPercent":    {baseFirePercent},
		"extraFirePer100OverlimitPercent": {firePer100},
		"extraFireCapPerBondPercent":      {extraFireCapPercent},
		"fullBondsBonusPercent":           {fullBondsBonusPercent},
		"burnChancePercent":               {burnChancePercent},
		"burnDamagePerSecondPercent":      {burnPercent},
	},
}, newCard)
