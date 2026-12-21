package laji

import (
	"maple/combat"
	"maple/kibo/factor/flash/chaofan"
	"maple/kibo/factor/flash/gancuililuo"
	"maple/kibo/factor/flash/lingqiaoconghui"
	"maple/kibo/factor/flash/xingyun"
	"maple/kibo/factor/flash/xinjirufen"
	"maple/kibo/factor/initial/jiejian"
	"maple/kibo/factor/initial/lingli"
)

const (
	markEnergy                   = 1
	baseFireVulnerabilityPercent = 1.5
	durationMS                   = 16_000
)

var extraFireVulnerabilityCapPercent = []float64{7.5, 9, 11.3, 13.5, 15}

var extraFireVulnerabilityPer100OverlimitPercent = []float64{0.4, 0.5, 0.6533, 0.8, 0.9}

var initialCandidates = []string{
	jiejian.ID, // 节俭
	lingli.ID,  // 凌厉
}

var flashCandidates = []string{
	gancuililuo.ID,     // 干脆利落
	lingqiaoconghui.ID, // 灵巧聪慧
	xinjirufen.ID,      // 心急如焚
	xingyun.ID,         // 幸运
	chaofan.ID,         // 超凡
}

var explosionPercent = []float64{986.6, 1183.9, 1479.8, 1775.8, 1973.1}

var jointStrike = combat.NewKiboJointStrike("辣辣冲撞", 40,
	combat.KiboHit{Frame: 40, Percent: []float64{251.1, 351.6, 452, 552.5, 652.9}},
)

var Definition = combat.NewKibo(combat.Gear{
	ID: "laji", Name: "辣鸡", Rarity: "3星",
	ActiveSkill: "燃尽了", CooldownMS: 18_000, JointStrike: jointStrike,
	KiboElement: "fire", CastDurationMS: combat.FramesMS(374),
	Signature: []combat.KiboHit{
		{Percent: explosionPercent, ToughnessRatio: 1.212},
	},
	OrdinarySkills: []combat.KiboSkillTiming{
		{Frames: 120, CooldownMS: 17_000, Priority: 3, GCDMS: 2_000, SelfGroup: 3, SelfMS: 13_000, PublicMS: 2_000}, // 501006
		{Frames: 117, CooldownMS: 4_000, Priority: 1, GCDMS: 2_000, SelfGroup: 1, SelfMS: 3_000, PublicMS: 2_000},   // 501011
	},
	InitialCandidates: initialCandidates, FlashCandidates: flashCandidates,
	Traits: []string{"聚能花纹"},
	Levels: combat.KiboLevels(combat.Stats{
		HP: 0.7438, Attack: 1.1786, Defense: 1.1146, BreakPower: 1, Overlimit: 0.4949, CritRate: 0.2928, CritDamage: 1.5,
		EnergyPerSecond: 0.1771, AutoEnergyRecharge: 0.0008, AttackEnergyRecharge: 0.0008,
	}),
	SourceBonuses: []combat.Stats{
		2: {HPFlat: 1600, AttackFlat: 50, DefenseFlat: 42},
		3: {HPFlat: 3200, AttackFlat: 100, DefenseFlat: 84, BreakPower: 3, CritRate: 0.0455},
		4: {HPFlat: 6400, AttackFlat: 200, DefenseFlat: 168, BreakPower: 6, CritRate: 0.091},
		5: {HPFlat: 11200, AttackFlat: 350, DefenseFlat: 294, BreakPower: 9, CritRate: 0.1375},
		6: {HPFlat: 13500, AttackFlat: 450, DefenseFlat: 338, BreakPower: 25, CritRate: 0.3375},
	},
	Skills: map[string][]float64{
		"fireDamagePercent":                            explosionPercent,
		"baseFireVulnerabilityPercent":                 {baseFireVulnerabilityPercent},
		"extraFireVulnerabilityPer100OverlimitPercent": extraFireVulnerabilityPer100OverlimitPercent,
		"extraFireVulnerabilityCapPercent":             extraFireVulnerabilityCapPercent,
		"durationMs":                                   {durationMS},
		"teamEnergyPerMark":                            {markEnergy},
		"kiboEnergyPerMarkGain":                        {0},
	},
}, newCard)
