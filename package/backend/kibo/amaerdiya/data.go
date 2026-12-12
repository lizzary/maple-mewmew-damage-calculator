package amaerdiya

import (
	"maple/kibo/factor/flash/chaofan"
	"maple/kibo/factor/flash/gancuililuo"
	"maple/kibo/factor/flash/lingqiaoconghui"
	"maple/kibo/factor/flash/xingyun"
	"maple/kibo/factor/flash/xinjirufen"
	"maple/kibo/factor/initial/qinjinziran"
	"maple/kibo/public"
)

const (
	wavePercent    = 0.7
	waveCapPercent = 7
	waveDurationMS = 5000
)

const baseDamagePercent = 2.7

var extraDamageCap = []float64{13.5, 16.2, 20.3, 24.3, 27}

var initialCandidates = []string{
	qinjinziran.ID, // 亲近自然
}

var flashCandidates = []string{
	gancuililuo.ID,     // 干脆利落
	lingqiaoconghui.ID, // 灵巧聪慧
	xinjirufen.ID,      // 心急如焚
	xingyun.ID,         // 幸运
	chaofan.ID,         // 超凡
}

var Definition = public.Definition("amaerdiya", "阿玛尔蒂亚", public.ActiveSkill{Name: "辉光甘泉", CooldownMS: 18_000}, "8星", map[string][]float64{
	"baseDamagePercent":           {baseDamagePercent},
	"extraDamagePer1000HPPercent": {.3, .4, .5, .6, .7},
	"extraDamageCapPercent":       extraDamageCap,
	"healKiboMaxHPPercent":        {3.5, 4.2, 5.3, 6.3, 7},
	"wavesDamagePercentPerHit":    {wavePercent},
	"wavesDurationMs":             {waveDurationMS},
	"wavesDamageCapPercent":       {waveCapPercent},
}, newCard, initialCandidates, flashCandidates, "层浪", "远古血脉")
