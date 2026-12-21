package lanlingou

import (
	"maple/combat"
	"maple/kibo/factor/flash/chaofan"
	"maple/kibo/factor/flash/gancuililuo"
	"maple/kibo/factor/flash/lingqiaoconghui"
	"maple/kibo/factor/flash/xingyun"
	"maple/kibo/factor/flash/xinjirufen"
	"maple/kibo/factor/initial/danshi"
	"maple/kibo/factor/initial/yonggan"
)

const energyBodyPercent = 12

var initialCandidates = []string{
	yonggan.ID, // 勇敢
	danshi.ID,  // 胆识
}

var flashCandidates = []string{
	gancuililuo.ID,     // 干脆利落
	lingqiaoconghui.ID, // 灵巧聪慧
	xinjirufen.ID,      // 心急如焚
	xingyun.ID,         // 幸运
	chaofan.ID,         // 超凡
}

var jointStrike = combat.NewKiboJointStrike("岚灵旋风", 40,
	combat.KiboHit{Frame: 40, Percent: []float64{251.1, 351.6, 452, 552.5, 652.9}},
)

var Definition = combat.NewKibo(combat.Gear{
	ID: "lanlingou", Name: "岚灵偶", Rarity: "1星",
	ActiveSkill: "激岚烈风", CooldownMS: 24_000, JointStrike: jointStrike,
	KiboElement: "wind", CastDurationMS: combat.FramesMS(80),
	// 旋风的七次接触均命中同一目标，在特技结束时统一结算。
	Signature: []combat.KiboHit{
		{Count: 7, Percent: []float64{232.7, 279.2, 349, 418.8, 465.4}, ToughnessRatio: 0.231},
	},
	InitialCandidates: initialCandidates, FlashCandidates: flashCandidates,
	Traits: []string{"能量体"},
	Levels: combat.KiboLevels(combat.Stats{
		HP: 1.0495, Attack: 0.5089, Defense: 2.129, BreakPower: 1, Overlimit: 0.4399, CritRate: 0.1176, CritDamage: 1.5,
		EnergyPerSecond: 0.0899, AutoEnergyRecharge: 0.0002, AttackEnergyRecharge: 0.0002,
	}),
	SourceBonuses: []combat.Stats{
		2: {HPFlat: 1600, AttackFlat: 50, DefenseFlat: 42},
		3: {HPFlat: 3200, AttackFlat: 100, DefenseFlat: 84, BreakPower: 3, CritRate: 0.0455},
		4: {HPFlat: 6400, AttackFlat: 200, DefenseFlat: 168, BreakPower: 6, CritRate: 0.091},
		5: {HPFlat: 11200, AttackFlat: 350, DefenseFlat: 294, BreakPower: 9, CritRate: 0.1375},
		6: {HPFlat: 13500, AttackFlat: 450, DefenseFlat: 338, BreakPower: 25, CritRate: 0.3375},
	},
	Skills: map[string][]float64{
		"maxWindDamagePercent":  {1628.9, 1954.4, 2443, 2931.6, 3257.8},
		"windMarks":             {1},
		"energyRechargePercent": {energyBodyPercent},
	},
}, newCard)
