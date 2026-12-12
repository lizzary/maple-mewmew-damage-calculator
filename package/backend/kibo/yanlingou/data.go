package yanlingou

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

const (
	baseFireDamagePercent = 1.5
	durationMS            = 16_000
)

var extraFireDamageCapPercent = []float64{7.5, 9, 11.3, 13.5, 15}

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

var Definition = public.Definition("yanlingou", "焰灵偶", public.ActiveSkill{Name: "灼焰火环", CooldownMS: 18_000}, "1星", map[string][]float64{
	"fireRingDamagePercent":                 {927.9, 1113.3, 1391.7, 1670.1, 1855.5},
	"baseFireDamagePercent":                 {baseFireDamagePercent},
	"extraFireDamagePer100OverlimitPercent": {0.4, 0.5, 0.7, 0.8, 0.9},
	"extraFireDamageCapPercent":             extraFireDamageCapPercent,
	"hitCount":                              {3},
	"durationMs":                            {durationMS},
	"energyRechargePercent":                 {public.EnergyBodyPercent},
}, newCard, initialCandidates, flashCandidates, "能量体")
