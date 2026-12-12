package liaoyanchilong

import (
	"maple/kibo/factor/flash/chaofan"
	"maple/kibo/factor/flash/dalishi"
	"maple/kibo/factor/flash/quanneng"
	"maple/kibo/factor/flash/tufaqixiang"
	"maple/kibo/factor/flash/wukongburu"
	"maple/kibo/factor/flash/xingyun"
	"maple/kibo/factor/initial/guore"
	"maple/kibo/public"
)

const (
	specialDamagePercent      = 54
	specialLossPerCastPercent = 18
)

var critRatePercent = []float64{8, 9.6, 12, 14.4, 16}
var critDamagePercent = []float64{15, 18, 22.5, 27, 30}

var initialCandidates = []string{
	guore.ID, // 过热
}

var flashCandidates = []string{
	quanneng.ID,    // 全能
	wukongburu.ID,  // 无孔不入
	tufaqixiang.ID, // 突发奇想
	dalishi.ID,     // 大力士
	xingyun.ID,     // 幸运
	chaofan.ID,     // 超凡
}

var Definition = public.Definition("liaoyanchilong", "燎焰炽龙", public.ActiveSkill{Name: "龙炎降世", CooldownMS: 18_000}, "6星", map[string][]float64{
	"critRatePercent":           critRatePercent,
	"critDamagePercent":         critDamagePercent,
	"impactFireDamagePercent":   {407.3, 488.5, 610.8, 733.1, 814.3},
	"breathFireDamagePercent":   {542.3, 651.7, 814.2, 977.7, 1086.1},
	"emberFireDamagePercent":    {407.3, 488.6, 610.7, 733.1, 814.4},
	"kiboPanelPercent":          {public.DragonBloodPercent},
	"specialDamagePercent":      {specialDamagePercent},
	"specialLossPerCastPercent": {specialLossPerCastPercent},
}, newCard, initialCandidates, flashCandidates, "龙族血脉", "龙炎")
