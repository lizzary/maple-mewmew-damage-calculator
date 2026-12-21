package leiguanmao

import (
	"maple/combat"
	"maple/kibo/factor/flash/chaofan"
	"maple/kibo/factor/flash/dalishi"
	"maple/kibo/factor/flash/quanneng"
	"maple/kibo/factor/flash/tufaqixiang"
	"maple/kibo/factor/flash/wukongburu"
	"maple/kibo/factor/flash/xingyun"
	"maple/kibo/factor/initial/congrong"
	"maple/kibo/factor/initial/lingli"
)

const (
	elementalPercent      = 14
	skillAttackDurationMS = 8_000
)

// 技能文案未列出起手的自身加攻。按战斗轨的属性变更元素和逐级覆盖取值。
var skillAttackPercent = []float64{1.1, 1.3, 1.5, 1.6, 1.8}

var initialCandidates = []string{
	lingli.ID,   // 凌厉
	congrong.ID, // 从容
}

var flashCandidates = []string{
	quanneng.ID,    // 全能
	wukongburu.ID,  // 无孔不入
	tufaqixiang.ID, // 突发奇想
	dalishi.ID,     // 大力士
	xingyun.ID,     // 幸运
	chaofan.ID,     // 超凡
}

var thunderOrbDamagePercent = []float64{399.1, 478.9, 598.6, 718.3, 798.1}

var jointStrike = combat.NewKiboJointStrike("雷冠冲击", 40,
	combat.KiboHit{Frame: 40, Percent: []float64{251.1, 351.6, 452, 552.5, 652.9}},
)

var Definition = combat.NewKibo(combat.Gear{
	ID: "leiguanmao", Name: "雷冠牦", Rarity: "5星",
	ActiveSkill: "雷冠之力", CooldownMS: 24_000, JointStrike: jointStrike,
	KiboElement: "thunder", KiboSecondary: "earth", CastDurationMS: combat.FramesMS(110),
	// 踩踏三段，环形发射器的八颗能量球全部命中。
	Signature: []combat.KiboHit{
		{Name: "雷冠之力·踩踏", Count: 3, Percent: []float64{266, 319.2, 399.1, 478.9, 532.1}, ToughnessRatio: 0.215},
		{Name: "雷冠之力·能量球", Count: 8, Percent: thunderOrbDamagePercent, ToughnessRatio: 0.323},
	},
	OrdinarySkills: []combat.KiboSkillTiming{
		{Frames: 140, CooldownMS: 17_000, InitialCooldownMS: 8_000, Priority: 3, GCDMS: 2_000, SelfGroup: 3, SelfMS: 6_800, PublicMS: 2_000}, // 507043
		{Frames: 115, CooldownMS: 10_000, Priority: 2, GCDMS: 2_000, SelfGroup: 2, SelfMS: 4_000, PublicMS: 2_000},                           // 507032
	},
	InitialCandidates: initialCandidates, FlashCandidates: flashCandidates,
	Traits: []string{"元素之角"},
	Levels: combat.KiboLevels(combat.Stats{
		HP: 0.6844, Attack: 1.4259, Defense: 0.6078, BreakPower: 1, Overlimit: 0.6322, CritRate: 0.4286, CritDamage: 1.5,
		EnergyPerSecond: 0.1577, AutoEnergyRecharge: 0.0005, AttackEnergyRecharge: 0.0005,
	}),
	SourceBonuses: []combat.Stats{
		2: {HPFlat: 1600, AttackFlat: 50, DefenseFlat: 42},
		3: {HPFlat: 3200, AttackFlat: 100, DefenseFlat: 84, BreakPower: 3, CritRate: 0.0455},
		4: {HPFlat: 6400, AttackFlat: 200, DefenseFlat: 168, BreakPower: 6, CritRate: 0.091},
		5: {HPFlat: 11200, AttackFlat: 350, DefenseFlat: 294, BreakPower: 9, CritRate: 0.1375},
		6: {HPFlat: 13500, AttackFlat: 450, DefenseFlat: 338, BreakPower: 25, CritRate: 0.3375},
	},
	Skills: map[string][]float64{
		"maxThunderStompDamagePercent": {798, 957.6, 1197.3, 1436.7, 1596.3},
		"thunderOrbDamagePercent":      thunderOrbDamagePercent,
		"kiboElementalDamagePercent":   {elementalPercent},
		"kiboAttackPercent":            skillAttackPercent,
		"kiboAttackDurationSeconds":    {skillAttackDurationMS / 1000},
	},
}, newCard)
