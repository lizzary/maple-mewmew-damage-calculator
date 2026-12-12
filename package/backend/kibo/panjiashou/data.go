package panjiashou

import (
	"maple/kibo/factor/flash/chaofan"
	"maple/kibo/factor/flash/gancuililuo"
	"maple/kibo/factor/flash/lingqiaoconghui"
	"maple/kibo/factor/flash/quanneng"
	"maple/kibo/factor/flash/wukongburu"
	"maple/kibo/factor/flash/xinjirufen"
	"maple/kibo/factor/initial/wenjian"
	"maple/kibo/factor/initial/xingdongpai"
	"maple/kibo/public"
)

const (
	kiboBreakEfficiencyPercent  = 25
	durationMS                  = 16_000
	earthMarks                  = 1
	attackPerBaseDefensePercent = 30
)

// Wiki 500137，petAttributeModel.preciseBaseAttributes 中的 DEF（属性 3）。
// 对应 1、10、20、…、100 级；不套用角色防御或奇波的临时增益。
var baseDefense = []float64{68.1666, 98.2401, 130.3185, 162.3969, 194.4753, 226.5537, 258.6321, 292.7154, 324.7938, 356.8722, 388.9506}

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

var Definition = public.Definition("panjiashou", "磐甲兽", public.ActiveSkill{Name: "护甲冲锋", CooldownMS: 24_000}, "4星", map[string][]float64{
	"kiboBreakEfficiencyPercent":  {kiboBreakEfficiencyPercent},
	"maxFirstEarthDamagePercent":  {232.1, 278.5, 347.9, 417.6, 464},
	"maxSecondEarthDamagePercent": {541.4, 649.7, 811.9, 974.4, 1082.7},
	"durationMs":                  {durationMS},
	"earthMarks":                  {earthMarks},
	"baseDefenseByLevelTier":      baseDefense,
	"attackPerBaseDefensePercent": {attackPerBaseDefensePercent},
}, newCard, initialCandidates, flashCandidates, "磐岩护甲")
