package yanlingou

import (
	"maple/combat"
	"maple/kibo/factor/flash/chaofan"
	"maple/kibo/factor/flash/gancuililuo"
	"maple/kibo/factor/flash/lingqiaoconghui"
	"maple/kibo/factor/flash/xingyun"
	"maple/kibo/factor/flash/xinjirufen"
	"maple/kibo/factor/initial/congrong"
	"maple/kibo/factor/initial/jiejian"
)

const (
	energyBodyPercent     = 12
	baseFireDamagePercent = 1.5
	hitCount              = 3
	durationMS            = 16_000
)

var extraFireDamageCapPercent = []float64{7.5, 9, 11.3, 13.5, 15}

var extraFireDamagePer100OverlimitPercent = []float64{0.4, 0.5, 0.6533, 0.8, 0.9}

var initialCandidates = []string{
	jiejian.ID,  // 节俭
	congrong.ID, // 从容
}

var flashCandidates = []string{
	gancuililuo.ID,     // 干脆利落
	lingqiaoconghui.ID, // 灵巧聪慧
	xinjirufen.ID,      // 心急如焚
	xingyun.ID,         // 幸运
	chaofan.ID,         // 超凡
}

var jointStrike = combat.NewKiboJointStrike("焰灵火球", 40,
	combat.KiboHit{Frame: 40, Percent: []float64{251.1, 351.6, 452, 552.5, 652.9}},
)

var Definition = combat.NewKibo(combat.Gear{
	ID: "yanlingou", Name: "焰灵偶", Rarity: "1星",
	ActiveSkill: "灼焰火环", CooldownMS: 18_000, JointStrike: jointStrike,
	KiboElement: "fire", CastDurationMS: combat.FramesMS(100),
	// 技能说明中的倍率为三次火环的合计，战斗逐级覆盖给出单次倍率。
	Signature: []combat.KiboHit{
		{Count: hitCount, Percent: []float64{309.3, 371.1, 463.9, 556.7, 618.5}, ToughnessRatio: 0.404},
	},
	JointStrikeFrames: 95, // 50000715
	OrdinarySkills: []combat.KiboSkillTiming{
		{Frames: 80, CooldownMS: 1_000, Response: combat.Light}, // 501052
		{Frames: 80, CooldownMS: 6_000, Response: combat.E},     // 501065
	},
	InitialCandidates: initialCandidates, FlashCandidates: flashCandidates,
	Traits: []string{"能量体"},
	Levels: combat.KiboLevels(combat.Stats{
		HP: 0.9548, Attack: 0.7786, Defense: 1.5048, BreakPower: 1, Overlimit: 0.4399, CritRate: 0.148, CritDamage: 1.5,
		EnergyPerSecond: 0.1574, AutoEnergyRecharge: 0.0002, AttackEnergyRecharge: 0.0002,
	}),
	SourceBonuses: []combat.Stats{
		2: {HPFlat: 1600, AttackFlat: 50, DefenseFlat: 42},
		3: {HPFlat: 3200, AttackFlat: 100, DefenseFlat: 84, BreakPower: 3, Overlimit: 48, OverlimitCritRate: 0.05},
		4: {HPFlat: 6400, AttackFlat: 200, DefenseFlat: 168, BreakPower: 6, Overlimit: 96, OverlimitCritRate: 0.1},
		5: {HPFlat: 11200, AttackFlat: 350, DefenseFlat: 294, BreakPower: 9, Overlimit: 144, OverlimitCritRate: 0.152},
		6: {HPFlat: 13500, AttackFlat: 450, DefenseFlat: 338, BreakPower: 25, Overlimit: 336, OverlimitCritRate: 0.36},
	},
	Skills: map[string][]float64{
		"fireRingDamagePercent":                 {927.9, 1113.3, 1391.7, 1670.1, 1855.5},
		"baseFireDamagePercent":                 {baseFireDamagePercent},
		"extraFireDamagePer100OverlimitPercent": extraFireDamagePer100OverlimitPercent,
		"extraFireDamageCapPercent":             extraFireDamageCapPercent,
		"hitCount":                              {hitCount},
		"durationMs":                            {durationMS},
		"energyRechargePercent":                 {energyBodyPercent},
	},
}, newCard)
