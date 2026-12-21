package liaoyanchilong

import (
	"maple/combat"
	"maple/kibo/factor/flash/chaofan"
	"maple/kibo/factor/flash/dalishi"
	"maple/kibo/factor/flash/quanneng"
	"maple/kibo/factor/flash/tufaqixiang"
	"maple/kibo/factor/flash/wukongburu"
	"maple/kibo/factor/flash/xingyun"
	"maple/kibo/factor/initial/guore"
)

const (
	dragonBloodPercent        = 4.7
	specialDamagePercent      = 54
	specialLossPerCastPercent = 18
)

var critRatePercent = []float64{8, 9.6, 12, 14.4, 16}
var critDamagePercent = []float64{15, 18, 22.5, 27, 30}

const buffDurationMS = 16000

var initialCandidates = []string{
	guore.ID, // 过热
}

var flashCandidates = []string{
	quanneng.ID,    // 全能
	wukongburu.ID,  // 无孔不入
	tufaqixiang.ID, // 突发奇想
	dalishi.ID,     // 大力士
	xingyun.ID,     // 幸运
	chaofan.ID,     // 超凡
}

var impactPercent = []float64{135.7, 162.9, 203.6, 244.3, 271.5}
var impactFollowUpPercent = []float64{67.9, 81.4, 101.8, 122.2, 135.7}

var jointStrike = combat.NewKiboJointStrike("燎焰坚翼", 56,
	combat.KiboHit{Frame: 40, Percent: []float64{251.1, 351.6, 452, 552.5, 652.9}},
)

var Definition = combat.NewKibo(combat.Gear{
	ID: "liaoyanchilong", Name: "燎焰炽龙", Rarity: "6星",
	ActiveSkill: "龙炎降世", CooldownMS: 18_000, JointStrike: jointStrike,
	KiboElement: "fire", CastDurationMS: combat.FramesMS(355),
	// 按五档伤害上限反推单目标段数。砸击 1+4、龙息 1+4+10、余烬 2+3，避免重复叠加范围判定。
	Signature: []combat.KiboHit{
		{Name: "龙炎降世·砸击", Percent: impactPercent, ToughnessRatio: 0.121},
		{Name: "龙炎降世·砸击", Count: 4, Percent: impactFollowUpPercent, ToughnessRatio: 0.061},
		{Name: "龙炎降世·龙息", Percent: impactPercent, ToughnessRatio: 0.121},
		{Name: "龙炎降世·龙息", Count: 4, Percent: []float64{33.9, 40.7, 50.9, 61.1, 67.9}, ToughnessRatio: 0.03},
		{Name: "龙炎降世·龙息", Count: 10, Percent: []float64{27.1, 32.6, 40.7, 48.9, 54.3}, ToughnessRatio: 0.024},
		{Name: "龙炎降世·余烬", Count: 2, Percent: impactFollowUpPercent, ToughnessRatio: 0.061},
		{Name: "龙炎降世·余烬", Count: 3, Percent: []float64{90.5, 108.6, 135.7, 162.9, 181}, ToughnessRatio: 0.081},
	},
	OrdinarySkills: []combat.KiboSkillTiming{
		{Frames: 266, CooldownMS: 17_000, Priority: 3, SelfGroup: 3, SelfMS: 13_000, PublicMS: 2_000},              // 501015
		{Frames: 122, CooldownMS: 10_000, Priority: 2, GCDMS: 2_000, SelfGroup: 2, SelfMS: 8_000, PublicMS: 2_000}, // 501026
	},
	InitialCandidates: initialCandidates, FlashCandidates: flashCandidates,
	Traits: []string{"龙族血脉", "龙炎"},
	Levels: combat.KiboLevels(combat.Stats{
		HP: 0.5082, Attack: 1.4463, Defense: 0.5242, BreakPower: 1, Overlimit: 1.3712, CritRate: 0.343, CritDamage: 1.5,
		EnergyPerSecond: 0.1169, AutoEnergyRecharge: 0.0004, AttackEnergyRecharge: 0.0004,
	}),
	SourceBonuses: []combat.Stats{
		2: {HPFlat: 1600, AttackFlat: 50, DefenseFlat: 42},
		3: {HPFlat: 3200, AttackFlat: 100, DefenseFlat: 84, BreakPower: 3, Overlimit: 48, OverlimitCritRate: 0.05},
		4: {HPFlat: 6400, AttackFlat: 200, DefenseFlat: 168, BreakPower: 6, Overlimit: 96, OverlimitCritRate: 0.1},
		5: {HPFlat: 11200, AttackFlat: 350, DefenseFlat: 294, BreakPower: 9, Overlimit: 144, OverlimitCritRate: 0.152},
		6: {HPFlat: 13500, AttackFlat: 450, DefenseFlat: 338, BreakPower: 25, Overlimit: 336, OverlimitCritRate: 0.36},
	},
	Skills: map[string][]float64{
		"critRatePercent":           critRatePercent,
		"critDamagePercent":         critDamagePercent,
		"impactFireDamagePercent":   {407.3, 488.5, 610.8, 733.1, 814.3},
		"breathFireDamagePercent":   {542.3, 651.7, 814.2, 977.7, 1086.1},
		"emberFireDamagePercent":    {407.3, 488.6, 610.7, 733.1, 814.4},
		"kiboPanelPercent":          {dragonBloodPercent},
		"specialDamagePercent":      {specialDamagePercent},
		"specialLossPerCastPercent": {specialLossPerCastPercent},
	},
}, newCard)
