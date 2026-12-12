package fengjianying

import (
	"maple/kibo/factor/flash/chaofan"
	"maple/kibo/factor/flash/gancuililuo"
	"maple/kibo/factor/flash/lingqiaoconghui"
	"maple/kibo/factor/flash/quanneng"
	"maple/kibo/factor/flash/wukongburu"
	"maple/kibo/factor/flash/xinjirufen"
	"maple/kibo/factor/initial/danshi"
	"maple/kibo/factor/initial/yonggan"
	"maple/kibo/public"
)

const (
	breakEfficiencyPercent = 12.5
	durationMS             = 16_000
)

var initialCandidates = []string{
	yonggan.ID, // 勇敢
	danshi.ID,  // 胆识
}

var flashCandidates = []string{
	gancuililuo.ID,     // 干脆利落
	wukongburu.ID,      // 无孔不入
	lingqiaoconghui.ID, // 灵巧聪慧
	quanneng.ID,        // 全能
	xinjirufen.ID,      // 心急如焚
	chaofan.ID,         // 超凡
}

var Definition = public.Definition("fengjianying", "风剪鹰", public.ActiveSkill{Name: "风锐翼展", CooldownMS: 24_000}, "4星", map[string][]float64{
	"breakEfficiencyPercent":     {breakEfficiencyPercent},
	"windDamagePercent":          {1464.3, 1757.1, 2196.4, 2635.7, 2928.5},
	"windMarks":                  {1},
	"durationMs":                 {durationMS},
	"kiboCritRatePercent":        {public.EagleEyeCritPercent},
	"kiboBreakEfficiencyPercent": {public.EagleEyeBreakPercent},
}, newCard, initialCandidates, flashCandidates, "鹰眼")
