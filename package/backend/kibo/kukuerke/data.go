package kukuerke

import (
	"maple/combat"
	"maple/kibo/factor/flash/chaofan"
	"maple/kibo/factor/flash/dalishi"
	"maple/kibo/factor/flash/quanneng"
	"maple/kibo/factor/flash/tufaqixiang"
	"maple/kibo/factor/flash/wukongburu"
	"maple/kibo/factor/flash/xingyun"
	"maple/kibo/factor/initial/weiguang"
)

const (
	markEnergy         = 1
	windDanceMaxStacks = 15
	windDanceSeconds   = 16
	windDancePercent   = 1.2
	woundSeconds       = 30
	woundPercent       = 2
	woundMaxStacks     = 3
)

var initialCandidates = []string{
	weiguang.ID, // 威光
}

var flashCandidates = []string{
	quanneng.ID,    // 全能
	wukongburu.ID,  // 无孔不入
	tufaqixiang.ID, // 突发奇想
	dalishi.ID,     // 大力士
	xingyun.ID,     // 幸运
	chaofan.ID,     // 超凡
}

var jointStrike = combat.NewKiboJointStrike("烈尾击", 40,
	combat.KiboHit{Frame: 40, Percent: []float64{251.1, 351.6, 452, 552.5, 652.9}},
)

var Definition = combat.NewKibo(combat.Gear{
	ID: "kukuerke", Name: "库库尔克", Rarity: "6星",
	ActiveSkill: "与风共舞", CooldownMS: 30_000, JointStrike: jointStrike,
	KiboElement: "wind", KiboSecondary: "water", CastDurationMS: combat.FramesMS(640),
	// 风暴持续段与消散段分别按五档技能说明的单目标上限折算。
	Signature: []combat.KiboHit{
		{Name: "与风共舞·风暴", Count: 28, Percent: []float64{48.7, 58.4, 73, 87.6, 97.3}, ToughnessRatio: 0.058},
		{Name: "与风共舞·爆发", Count: 4, Percent: []float64{85.1, 102.2, 127.7, 153.3, 170.3}, ToughnessRatio: 0.101},
	},
	OrdinarySkills: []combat.KiboSkillTiming{
		{Frames: 110, CooldownMS: 26_000, Priority: 2, GCDMS: 2_000, SelfGroup: 4, SelfMS: 26_000, PublicMS: 2_000}, // 504033
		{Frames: 125, CooldownMS: 4_000, Priority: 4, GCDMS: 2_000, SelfGroup: 50_000, SelfMS: 2_000},               // 502011
	},
	InitialCandidates: initialCandidates, FlashCandidates: flashCandidates,
	Traits: []string{"钢尾", "聚能花纹"},
	Levels: combat.KiboLevels(combat.Stats{
		HP: 0.9513, Attack: 1.0756, Defense: 1.3118, BreakPower: 1, Overlimit: 0.6446, CritRate: 0.2881, CritDamage: 1.5,
		EnergyPerSecond: 0.1169, AutoEnergyRecharge: 0.0005, AttackEnergyRecharge: 0.0005,
	}),
	SourceBonuses: []combat.Stats{
		2: {HPFlat: 1600, AttackFlat: 50, DefenseFlat: 42},
		3: {HPFlat: 3200, AttackFlat: 100, DefenseFlat: 84, BreakPower: 3, Overlimit: 48, OverlimitCritRate: 0.05},
		4: {HPFlat: 6400, AttackFlat: 200, DefenseFlat: 168, BreakPower: 6, Overlimit: 96, OverlimitCritRate: 0.1},
		5: {HPFlat: 11200, AttackFlat: 350, DefenseFlat: 294, BreakPower: 9, Overlimit: 144, OverlimitCritRate: 0.152},
		6: {HPFlat: 13500, AttackFlat: 450, DefenseFlat: 338, BreakPower: 25, Overlimit: 336, OverlimitCritRate: 0.36},
	},
	Skills: map[string][]float64{
		"stormWindDamagePercent":    {1363.6, 1635.2, 2044, 2452.8, 2724.4},
		"windBurstDamagePercent":    {340.4, 408.8, 510.8, 613.2, 681.2},
		"kiboAttackPerStackPercent": {windDancePercent},
		"windDanceMaxStacks":        {windDanceMaxStacks},
		"windDanceSeconds":          {windDanceSeconds},
		"woundPerSecondPercent":     {woundPercent},
		"woundSeconds":              {woundSeconds},
		"woundMaxStacks":            {woundMaxStacks},
		"teamEnergyPerMark":         {markEnergy},
		"kiboEnergyPerMark":         {0},
	},
}, newCard)
