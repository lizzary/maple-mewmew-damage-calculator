package fengyishijiu

import (
	"maple/kibo/factor/flash/chaofan"
	"maple/kibo/factor/flash/dalishi"
	"maple/kibo/factor/flash/quanneng"
	"maple/kibo/factor/flash/tufaqixiang"
	"maple/kibo/factor/flash/wukongburu"
	"maple/kibo/factor/flash/xingyun"
	"maple/kibo/factor/initial/wujuwushu"
	"maple/kibo/public"
)

const (
	critPercent            = 5
	windDamagePercent      = 9
	selfPenetrationPercent = 18
)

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

var Definition = public.Definition("fengyishijiu", "风翼狮鹫", public.ActiveSkill{Name: "疾风圣羽", CooldownMS: 24_000}, "6星", map[string][]float64{
	"featherDamagePercent":          {377.8, 453.4, 566.7, 680.1, 755.6},
	"featherBlastPercent":           {252, 302.4, 377.7, 453.3, 503.7},
	"critRatePercent":               {critPercent},
	"windPressureDamagePercent":     {windDamagePercent},
	"selfDefensePenetrationPercent": {selfPenetrationPercent},
}, newCard, initialCandidates, flashCandidates, "风压", "天空领主")
