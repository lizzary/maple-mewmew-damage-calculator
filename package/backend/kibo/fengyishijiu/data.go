package fengyishijiu

import (
	"maple/combat"
	"maple/kibo/factor/flash/chaofan"
	"maple/kibo/factor/flash/dalishi"
	"maple/kibo/factor/flash/quanneng"
	"maple/kibo/factor/flash/tufaqixiang"
	"maple/kibo/factor/flash/wukongburu"
	"maple/kibo/factor/flash/xingyun"
	"maple/kibo/factor/initial/wujuwushu"
)

const (
	blastName              = "疾风圣羽·引爆"
	featherCount           = 9
	critPercent            = 5
	windDamagePercent      = 9
	selfPenetrationPercent = 18
)

const windDurationMS = 8000
const buffDurationMS = 16000

var initialCandidates = []string{
	wujuwushu.ID, // 无拘无束
}

var flashCandidates = []string{
	quanneng.ID,    // 全能
	wukongburu.ID,  // 无孔不入
	tufaqixiang.ID, // 突发奇想
	dalishi.ID,     // 大力士
	xingyun.ID,     // 幸运
	chaofan.ID,     // 超凡
}

var featherDamagePercent = []float64{377.8, 453.4, 566.7, 680.1, 755.6}

var jointStrike = combat.NewKiboJointStrike("风翼猛击", 56,
	combat.KiboHit{Frame: 40, Percent: []float64{251.1, 351.6, 452, 552.5, 652.9}},
)

var Definition = combat.NewKibo(combat.Gear{
	ID: "fengyishijiu", Name: "风翼狮鹫", Rarity: "6星",
	ActiveSkill: "疾风圣羽", CooldownMS: 24_000, JointStrike: jointStrike,
	KiboElement: "wind", KiboSecondary: "light", CastDurationMS: combat.FramesMS(284),
	// 九支羽毛各直击一次，引爆时每支三段。
	Signature: []combat.KiboHit{
		{Name: "疾风圣羽·羽毛", Count: featherCount, Percent: featherDamagePercent, ToughnessRatio: 0.323},
		{Name: blastName, Count: 27, Percent: []float64{84, 100.8, 125.9, 151.1, 167.9}, ToughnessRatio: 0.072},
	},
	OrdinarySkills: []combat.KiboSkillTiming{
		{Frames: 110, CooldownMS: 26_000, Priority: 2, GCDMS: 2_000, SelfGroup: 4, SelfMS: 26_000, PublicMS: 2_000}, // 504033
		{Frames: 94, CooldownMS: 4_000, Priority: 3, GCDMS: 2_000, SelfGroup: 1, SelfMS: 4_000, PublicMS: 2_000},    // 504071
	},
	InitialCandidates: initialCandidates, FlashCandidates: flashCandidates,
	Traits: []string{"风压", "天空领主"},
	Levels: combat.KiboLevels(combat.Stats{
		HP: 0.6929, Attack: 1.4463, Defense: 0.6197, BreakPower: 1, Overlimit: 0.6446, CritRate: 0.4347, CritDamage: 1.5,
		EnergyPerSecond: 0.1607, AutoEnergyRecharge: 0.0004, AttackEnergyRecharge: 0.0004,
	}),
	SourceBonuses: []combat.Stats{
		2: {HPFlat: 1600, AttackFlat: 50, DefenseFlat: 42},
		3: {HPFlat: 3200, AttackFlat: 100, DefenseFlat: 84, BreakPower: 3, CritRate: 0.0455},
		4: {HPFlat: 6400, AttackFlat: 200, DefenseFlat: 168, BreakPower: 6, CritRate: 0.091},
		5: {HPFlat: 11200, AttackFlat: 350, DefenseFlat: 294, BreakPower: 9, CritRate: 0.1375},
		6: {HPFlat: 13500, AttackFlat: 450, DefenseFlat: 338, BreakPower: 25, CritRate: 0.3375},
	},
	Skills: map[string][]float64{
		"featherDamagePercent":          featherDamagePercent,
		"featherBlastPercent":           {252, 302.4, 377.7, 453.3, 503.7},
		"critRatePercent":               {critPercent},
		"windPressureDamagePercent":     {windDamagePercent},
		"selfDefensePenetrationPercent": {selfPenetrationPercent},
	},
}, newCard)
