package dianjutang

import "maple/kibo/public"

const (
	baseOverlimitCritRatePercent = 1.5
	conductivityPercent          = 14
	chargePercent                = 2.4
	maxChargeStacks              = 3
	chargeDurationMS             = 20000
	durationMS                   = 16000
)

var extraCritRateCap = []float64{9, 10.8, 13.5, 16.2, 18}

var Definition = public.Definition("dianjutang", "电锯螳", public.ActiveSkill{Name: "雷暴旋风", CooldownMS: 24_000}, "6星", map[string][]float64{
	"maxThunderDamagePercent":             {1830.1, 2196.1, 2745.1, 3294.5, 3660.5},
	"baseOverlimitCritRatePercent":        {baseOverlimitCritRatePercent},
	"extraCritRatePer100OverlimitPercent": {0.5, 0.6, 0.8, 1, 1.1},
	"extraOverlimitCritRateCapPercent":    extraCritRateCap,
	"thunderMarks":                        {1},
	"thunderDamagePercent":                {conductivityPercent},
	"kiboCritRatePerStackPercent":         {chargePercent},
	"maxChargeStacks":                     {maxChargeStacks},
}, newCard, "快速充电", "导电体")
