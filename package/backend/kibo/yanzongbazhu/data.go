package yanzongbazhu

import (
	"maple/combat"
	"maple/kibo/factor/flash/chaofan"
	"maple/kibo/factor/flash/gancuililuo"
	"maple/kibo/factor/flash/lingqiaoconghui"
	"maple/kibo/factor/flash/quanneng"
	"maple/kibo/factor/flash/wukongburu"
	"maple/kibo/factor/flash/xinjirufen"
	"maple/kibo/factor/initial/jiejian"
	"maple/kibo/factor/initial/liluo"
	"maple/kibo/factor/initial/wusi"
)

const (
	burnPercent       = 4
	burnChancePercent = 10
	burnDurationMS    = 16_000
	breakTakenPercent = 25
	durationMS        = 16000
)

var initialCandidates = []string{
	liluo.ID,   // 利落
	wusi.ID,    // 无私
	jiejian.ID, // 节俭
}

var flashCandidates = []string{
	gancuililuo.ID,     // 干脆利落
	wukongburu.ID,      // 无孔不入
	lingqiaoconghui.ID, // 灵巧聪慧
	quanneng.ID,        // 全能
	xinjirufen.ID,      // 心急如焚
	chaofan.ID,         // 超凡
}

var fireDamagePerRollHitPercent = []float64{274.6, 329.5, 411.8, 494.2, 549.1}

var jointStrike = combat.NewKiboJointStrike("炎鬃冲撞", 40,
	combat.KiboHit{Frame: 40, Percent: []float64{251.1, 351.6, 452, 552.5, 652.9}},
)

var Definition = combat.NewKibo(combat.Gear{
	ID: "yanzongbazhu", Name: "炎鬃霸主", Rarity: "5星",
	ActiveSkill: "烈焰滚滚", CooldownMS: 18_000, JointStrike: jointStrike,
	KiboElement: "fire", KiboSecondary: "earth", CastDurationMS: combat.FramesMS(420),
	// 滚动判定覆盖第 31 至 199 帧（不含末帧），间隔 150 ms。按全程接触的上限计 19 次，跳砸另有 4 段。
	Signature: []combat.KiboHit{
		{Name: "烈焰滚滚·滚动", Count: 19, Percent: fireDamagePerRollHitPercent, ToughnessRatio: 0.202},
		{Name: "烈焰滚滚·跳砸", Count: 4, Percent: []float64{205.9, 247.1, 308.9, 370.6, 411.8}, ToughnessRatio: 0.151},
	},
	OrdinarySkills: []combat.KiboSkillTiming{
		{Frames: 251, CooldownMS: 26_000, Priority: 4, SelfGroup: 4, SelfMS: 20_000, PublicMS: 2_000},             // 501016
		{Frames: 117, CooldownMS: 4_000, Priority: 1, GCDMS: 2_000, SelfGroup: 1, SelfMS: 3_000, PublicMS: 2_000}, // 501021
	},
	InitialCandidates: initialCandidates, FlashCandidates: flashCandidates,
	Traits: []string{"引火体质"},
	Levels: combat.KiboLevels(combat.Stats{
		HP: 0.9033, Attack: 1.2889, Defense: 0.8418, BreakPower: 1.5, Overlimit: 0.5609, CritRate: 0.3201, CritDamage: 1.5,
		EnergyPerSecond: 0.2007, AutoEnergyRecharge: 0.0002, AttackEnergyRecharge: 0.0002,
	}),
	SourceBonuses: []combat.Stats{
		2: {HPFlat: 1600, AttackFlat: 50, DefenseFlat: 42},
		3: {HPFlat: 3200, AttackFlat: 100, DefenseFlat: 84, BreakPower: 3, CritRate: 0.0455},
		4: {HPFlat: 6400, AttackFlat: 200, DefenseFlat: 168, BreakPower: 6, CritRate: 0.091},
		5: {HPFlat: 11200, AttackFlat: 350, DefenseFlat: 294, BreakPower: 9, CritRate: 0.1375},
		6: {HPFlat: 13500, AttackFlat: 450, DefenseFlat: 338, BreakPower: 25, CritRate: 0.3375},
	},
	Skills: map[string][]float64{
		"fireDamagePerRollHitPercent": fireDamagePerRollHitPercent,
		"maxFireSlamDamagePercent":    {823.6, 988.4, 1235.6, 1482.4, 1647.2},
		"breakTakenPercent":           {breakTakenPercent},
		"kiboBurnChancePercent":       {burnChancePercent},
		"kiboBurnPerSecondPercent":    {burnPercent},
		"kiboBurnDurationSeconds":     {burnDurationMS / 1000},
	},
}, newCard)
