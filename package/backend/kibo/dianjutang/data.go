package dianjutang

import (
	"maple/kibo/factor/flash/chaofan"
	"maple/kibo/factor/flash/dalishi"
	"maple/kibo/factor/flash/quanneng"
	"maple/kibo/factor/flash/tufaqixiang"
	"maple/kibo/factor/flash/wukongburu"
	"maple/kibo/factor/flash/xingyun"
	"maple/kibo/factor/initial/leibaoshizhe"
	"maple/kibo/public"
)

const (
	baseOverlimitCritRatePercent = 1.5
	conductivityPercent          = 14
	chargePercent                = 2.4
	maxChargeStacks              = 3
	chargeDurationMS             = 20000
	durationMS                   = 16000
)

var extraCritRateCap = []float64{9, 10.8, 13.5, 16.2, 18}

var initialCandidates = []string{
	leibaoshizhe.ID, // 雷暴使者
}

var flashCandidates = []string{
	quanneng.ID,    // 全能
	wukongburu.ID,  // 无孔不入
	tufaqixiang.ID, // 突发奇想
	dalishi.ID,     // 大力士
	xingyun.ID,     // 幸运
	chaofan.ID,     // 超凡
}

var Definition = public.Definition("dianjutang", "电锯螳", public.ActiveSkill{Name: "雷暴旋风", CooldownMS: 24_000}, "6星", map[string][]float64{
	"maxThunderDamagePercent":             {1830.1, 2196.1, 2745.1, 3294.5, 3660.5},
	"baseOverlimitCritRatePercent":        {baseOverlimitCritRatePercent},
	"extraCritRatePer100OverlimitPercent": {0.5, 0.6, 0.8, 1, 1.1},
	"extraOverlimitCritRateCapPercent":    extraCritRateCap,
	"thunderMarks":                        {1},
	"thunderDamagePercent":                {conductivityPercent},
	"kiboCritRatePerStackPercent":         {chargePercent},
	"maxChargeStacks":                     {maxChargeStacks},
}, newCard, initialCandidates, flashCandidates, "快速充电", "导电体")
