package huanyinghou

import (
	"maple/kibo/factor/flash/chaofan"
	"maple/kibo/factor/flash/dalishi"
	"maple/kibo/factor/flash/quanneng"
	"maple/kibo/factor/flash/tufaqixiang"
	"maple/kibo/factor/flash/wukongburu"
	"maple/kibo/factor/flash/xingyun"
	"maple/kibo/factor/initial/danshi"
	"maple/kibo/factor/initial/yonggan"
	"maple/kibo/public"
)

const (
	kiboCritDamagePercent     = 4.5
	durationMS                = 16_000
	thunderMarks              = 1
	woundDamagePerTickPercent = 2
	woundTickMS               = 1_000
	woundDurationMS           = 30_000
	woundMaxStacks            = 3
)

var initialCandidates = []string{
	yonggan.ID, // 勇敢
	danshi.ID,  // 胆识
}

var flashCandidates = []string{
	quanneng.ID,    // 全能
	wukongburu.ID,  // 无孔不入
	tufaqixiang.ID, // 突发奇想
	dalishi.ID,     // 大力士
	xingyun.ID,     // 幸运
	chaofan.ID,     // 超凡
}

var Definition = public.Definition("huanyinghou", "环影猴", public.ActiveSkill{Name: "环影连击", CooldownMS: 24_000}, "4星", map[string][]float64{
	"maxThunderDamagePercent":   {1629.1, 1954.7, 2443.1, 2931.5, 3257.1},
	"kiboCritDamagePercent":     {kiboCritDamagePercent},
	"durationMs":                {durationMS},
	"thunderMarks":              {thunderMarks},
	"woundDamagePerTickPercent": {woundDamagePerTickPercent},
	"woundTickMs":               {woundTickMS},
	"woundDurationMs":           {woundDurationMS},
	"woundMaxStacks":            {woundMaxStacks},
}, newCard, initialCandidates, flashCandidates, "钢尾")
