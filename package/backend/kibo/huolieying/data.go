package huolieying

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

var Definition = public.Definition("huolieying", "火烈鹰", public.ActiveSkill{Name: "烈火龙卷", CooldownMS: 24_000}, "3星", map[string][]float64{
	"maxFireDamagePercent":       {1628.9, 1954.7, 2442.9, 2932, 3257.8},
	"fireMarks":                  {1},
	"kiboCritRatePercent":        {public.EagleEyeCritPercent},
	"kiboBreakEfficiencyPercent": {public.EagleEyeBreakPercent},
}, newCard, initialCandidates, flashCandidates, "鹰眼")
