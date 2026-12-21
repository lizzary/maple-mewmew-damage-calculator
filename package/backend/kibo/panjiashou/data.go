package panjiashou

import (
	"maple/combat"
	"maple/kibo/factor/flash/chaofan"
	"maple/kibo/factor/flash/gancuililuo"
	"maple/kibo/factor/flash/lingqiaoconghui"
	"maple/kibo/factor/flash/quanneng"
	"maple/kibo/factor/flash/wukongburu"
	"maple/kibo/factor/flash/xinjirufen"
	"maple/kibo/factor/initial/wenjian"
	"maple/kibo/factor/initial/xingdongpai"
)

const (
	kiboBreakEfficiencyPercent  = 25
	durationMS                  = 16_000
	earthMarks                  = 1
	attackPerBaseDefensePercent = 30
)

var initialCandidates = []string{
	wenjian.ID,     // 稳健
	xingdongpai.ID, // 行动派
}

var flashCandidates = []string{
	gancuililuo.ID,     // 干脆利落
	wukongburu.ID,      // 无孔不入
	lingqiaoconghui.ID, // 灵巧聪慧
	quanneng.ID,        // 全能
	xinjirufen.ID,      // 心急如焚
	chaofan.ID,         // 超凡
}

var jointStrike = combat.NewKiboJointStrike("磐甲撞击", 40,
	combat.KiboHit{Frame: 40, Percent: []float64{251.1, 351.6, 452, 552.5, 652.9}},
)

var chargePercent = []float64{77.3, 92.8, 116, 139.2, 154.7}

var Definition = combat.NewKibo(combat.Gear{
	ID: "panjiashou", Name: "磐甲兽", Rarity: "4星",
	ActiveSkill: "护甲冲锋", CooldownMS: 24_000, JointStrike: jointStrike,
	// 按首撞第 62 帧立即接上 286 帧的派生动作计时，省去首段原有的收招。
	KiboElement: "earth", CastDurationMS: combat.FramesMS(62 + 286),
	Signature: []combat.KiboHit{
		{Percent: chargePercent, ToughnessRatio: 0.162},
		// 首段顶击与二段撞击各三次，倍率和削韧相同。
		{Count: 6, Percent: []float64{51.6, 61.9, 77.3, 92.8, 103.1}, ToughnessRatio: 0.108},
		{Percent: []float64{154.7, 185.6, 232, 278.4, 309.3}, ToughnessRatio: 0.323},
		{Count: 3, Percent: chargePercent, ToughnessRatio: 0.162},
	},
	InitialCandidates: initialCandidates, FlashCandidates: flashCandidates,
	Traits: []string{"磐岩护甲"},
	Levels: combat.KiboLevels(combat.Stats{
		HP: 1.1481, Attack: 0.5735, Defense: 2.0049, BreakPower: 2, Overlimit: 0.5224, CritRate: 0.1325, CritDamage: 1.5,
		EnergyPerSecond: 0.1468, AutoEnergyRecharge: 0.0002, AttackEnergyRecharge: 0.0002,
	}),
	SourceBonuses: []combat.Stats{
		2: {HPFlat: 1600, AttackFlat: 50, DefenseFlat: 42},
		3: {HPFlat: 3200, AttackFlat: 100, DefenseFlat: 84, BreakPower: 3, CritRate: 0.0455},
		4: {HPFlat: 6400, AttackFlat: 200, DefenseFlat: 168, BreakPower: 6, CritRate: 0.091},
		5: {HPFlat: 11200, AttackFlat: 350, DefenseFlat: 294, BreakPower: 9, CritRate: 0.1375},
		6: {HPFlat: 13500, AttackFlat: 450, DefenseFlat: 338, BreakPower: 25, CritRate: 0.3375},
	},
	Skills: map[string][]float64{
		"kiboBreakEfficiencyPercent":  {kiboBreakEfficiencyPercent},
		"maxFirstEarthDamagePercent":  {232.1, 278.5, 347.9, 417.6, 464},
		"maxSecondEarthDamagePercent": {541.4, 649.7, 811.9, 974.4, 1082.7},
		"durationMs":                  {durationMS},
		"earthMarks":                  {earthMarks},
		"attackPerBaseDefensePercent": {attackPerBaseDefensePercent},
	},
}, newCard)
