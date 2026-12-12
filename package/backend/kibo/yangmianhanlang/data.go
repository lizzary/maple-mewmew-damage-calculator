package yangmianhanlang

import (
	"maple/kibo/factor/flash/chaofan"
	"maple/kibo/factor/flash/dalishi"
	"maple/kibo/factor/flash/quanneng"
	"maple/kibo/factor/flash/tufaqixiang"
	"maple/kibo/factor/flash/wukongburu"
	"maple/kibo/factor/flash/xingyun"
	"maple/kibo/factor/initial/kaixinguo"
	"maple/kibo/factor/initial/lingli"
	"maple/kibo/public"
)

const (
	woundDamagePerTickPercent = 2
	earthMarks                = 1
	woundTickMS               = 1_000
	woundDurationMS           = 30_000
	woundMaxStacks            = 3
	extraHitChancePercent     = 20
	extraHitDamagePercent     = 46
)

var initialCandidates = []string{
	lingli.ID,    // 凌厉
	kaixinguo.ID, // 开心果
}

var flashCandidates = []string{
	quanneng.ID,    // 全能
	wukongburu.ID,  // 无孔不入
	tufaqixiang.ID, // 突发奇想
	dalishi.ID,     // 大力士
	xingyun.ID,     // 幸运
	chaofan.ID,     // 超凡
}

var Definition = public.Definition("yangmianhanlang", "羊面悍狼", public.ActiveSkill{Name: "十字强袭", CooldownMS: 24_000}, "4星", map[string][]float64{
	"maxFirstEarthDamagePercent":  {325.7, 390.9, 488.7, 586.4, 651.6},
	"maxAmbushEarthDamagePercent": {1302.9, 1563.5, 1954.8, 2345.7, 2606.3},
	"woundDamagePerTickPercent":   {woundDamagePerTickPercent},
	"earthMarks":                  {earthMarks},
	"woundTickMs":                 {woundTickMS},
	"woundDurationMs":             {woundDurationMS},
	"woundMaxStacks":              {woundMaxStacks},
	"extraHitChancePercent":       {extraHitChancePercent},
	"extraHitDamagePercent":       {extraHitDamagePercent},
}, newCard, initialCandidates, flashCandidates, "撕裂之爪")
