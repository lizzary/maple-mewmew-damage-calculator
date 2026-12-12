package laji

import (
	"maple/kibo/factor/flash/chaofan"
	"maple/kibo/factor/flash/gancuililuo"
	"maple/kibo/factor/flash/lingqiaoconghui"
	"maple/kibo/factor/flash/xingyun"
	"maple/kibo/factor/flash/xinjirufen"
	"maple/kibo/factor/initial/jiejian"
	"maple/kibo/factor/initial/lingli"
	"maple/kibo/public"
)

const (
	baseFireVulnerabilityPercent = 1.5
	durationMS                   = 16_000
	kiboEnergyPerMarkGain        = 1
)

var extraFireVulnerabilityCapPercent = []float64{7.5, 9, 11.3, 13.5, 15}

var initialCandidates = []string{
	jiejian.ID, // 节俭
	lingli.ID,  // 凌厉
}

var flashCandidates = []string{
	gancuililuo.ID,     // 干脆利落
	lingqiaoconghui.ID, // 灵巧聪慧
	xinjirufen.ID,      // 心急如焚
	xingyun.ID,         // 幸运
	chaofan.ID,         // 超凡
}

var Definition = public.Definition("laji", "辣鸡", public.ActiveSkill{Name: "燃尽了", CooldownMS: 18_000}, "3星", map[string][]float64{
	"fireDamagePercent":                            {986.6, 1183.9, 1479.8, 1775.8, 1973.1},
	"baseFireVulnerabilityPercent":                 {baseFireVulnerabilityPercent},
	"extraFireVulnerabilityPer100OverlimitPercent": {0.4, 0.5, 0.7, 0.8, 0.9},
	"extraFireVulnerabilityCapPercent":             extraFireVulnerabilityCapPercent,
	"durationMs":                                   {durationMS},
	"kiboEnergyPerMarkGain":                        {kiboEnergyPerMarkGain},
}, newCard, initialCandidates, flashCandidates, "聚能花纹")
