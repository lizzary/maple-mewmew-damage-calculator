package sanjiaoxi

import (
	"maple/combat"
	"maple/kibo/factor/flash/chaofan"
	"maple/kibo/factor/flash/dalishi"
	"maple/kibo/factor/flash/quanneng"
	"maple/kibo/factor/flash/tufaqixiang"
	"maple/kibo/factor/flash/wukongburu"
	"maple/kibo/factor/flash/xingyun"
	"maple/kibo/factor/initial/wanqiangdouzhi"
)

const hunterAttackPercent = 15

var initialCandidates = []string{
	wanqiangdouzhi.ID, // 顽强斗志
}

var flashCandidates = []string{
	quanneng.ID,    // 全能
	wukongburu.ID,  // 无孔不入
	tufaqixiang.ID, // 突发奇想
	dalishi.ID,     // 大力士
	xingyun.ID,     // 幸运
	chaofan.ID,     // 超凡
}

var jointStrike = combat.NewKiboJointStrike("三角突刺", 40,
	combat.KiboHit{Frame: 40, Percent: []float64{251.1, 351.6, 452, 552.5, 652.9}},
)

var Definition = combat.NewKibo(combat.Gear{
	ID: "sanjiaoxi", Name: "三角蜥", Rarity: "5星",
	ActiveSkill: "砸地锤击", CooldownMS: 24_000, JointStrike: jointStrike,
	KiboElement: "earth", CastDurationMS: combat.FramesMS(174),
	Signature: []combat.KiboHit{
		{Count: 3, Percent: []float64{542.9, 651.5, 814.4, 977.3, 1085.9}, ToughnessRatio: 0.539},
	},
	InitialCandidates: initialCandidates, FlashCandidates: flashCandidates,
	Traits: []string{"资深猎手"},
	Levels: combat.KiboLevels(combat.Stats{
		HP: 0.4651, Attack: 1.304, Defense: 0.4536, BreakPower: 1, Overlimit: 1.1866, CritRate: 0.3093, CritDamage: 1.5,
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
		"maxEarthDamagePercent":          {1628.7, 1954.5, 2443.2, 2931.9, 3257.7},
		"kiboAttackAgainstBrokenPercent": {hunterAttackPercent},
	},
}, newCard)
