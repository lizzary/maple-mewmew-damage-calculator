package zuanshanxi

import (
	"maple/kibo/factor/flash/chaofan"
	"maple/kibo/factor/flash/gancuililuo"
	"maple/kibo/factor/flash/lingqiaoconghui"
	"maple/kibo/factor/flash/xingyun"
	"maple/kibo/factor/flash/xinjirufen"
	"maple/kibo/factor/initial/congrong"
	"maple/kibo/factor/initial/jiejian"
	"maple/kibo/public"
)

const baseDefensePercent = 3.6

var extraDefenseCap = []float64{18, 21.6, 27, 32.4, 36}

var initialCandidates = []string{
	jiejian.ID,  // 节俭
	congrong.ID, // 从容
}

var flashCandidates = []string{
	gancuililuo.ID,     // 干脆利落
	lingqiaoconghui.ID, // 灵巧聪慧
	xinjirufen.ID,      // 心急如焚
	xingyun.ID,         // 幸运
	chaofan.ID,         // 超凡
}

var Definition = public.Definition("zuanshanxi", "钻山蜥", public.ActiveSkill{Name: "钻山猛击", CooldownMS: 18_000}, "4星", map[string][]float64{
	"earthDamagePercentPerHit":   {261.3, 313.6, 392, 470.4, 522.7},
	"hits":                       {4},
	"baseDefensePercent":         {baseDefensePercent},
	"defensePer1000HPPercent":    {.4, .5, .7, .8, .9},
	"extraDefenseCapPercent":     extraDefenseCap,
	"selfDamageReductionPercent": {60},
	"selfHPThresholdPercent":     {80},
}, newCard, initialCandidates, flashCandidates, "积层角质")
