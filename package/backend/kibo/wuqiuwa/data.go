package wuqiuwa

import (
	"maple/kibo/factor/flash/chaofan"
	"maple/kibo/factor/flash/gancuililuo"
	"maple/kibo/factor/flash/lingqiaoconghui"
	"maple/kibo/factor/flash/xingyun"
	"maple/kibo/factor/flash/xinjirufen"
	"maple/kibo/factor/initial/laladui"
	"maple/kibo/factor/initial/xietiao"
	"maple/kibo/public"
)

const (
	baseDarkVulnerabilityPercent = 1.5
	durationMS                   = 16_000
	curseChancePercent           = 30
	curseDamagePerTickPercent    = 4
	curseTickMS                  = 2_000
	curseDurationMS              = 10_000
	curseFinalDamagePercent      = 12
	curseMaxStacks               = 1
)

var extraDarkVulnerabilityCapPercent = []float64{7.5, 9, 11.3, 13.5, 15}

var initialCandidates = []string{
	laladui.ID, // 啦啦队
	xietiao.ID, // 协调
}

var flashCandidates = []string{
	gancuililuo.ID,     // 干脆利落
	lingqiaoconghui.ID, // 灵巧聪慧
	xinjirufen.ID,      // 心急如焚
	xingyun.ID,         // 幸运
	chaofan.ID,         // 超凡
}

var Definition = public.Definition("wuqiuwa", "雾球蛙", public.ActiveSkill{Name: "雾球毒舌", CooldownMS: 18_000}, "3星", map[string][]float64{
	"maxDarkDamagePercent":                      {987, 1184, 1480, 1776, 1973},
	"baseDarkVulnerabilityPercent":              {baseDarkVulnerabilityPercent},
	"extraDarkVulnerabilityPer100AttackPercent": {0.2, 0.3, 0.4, 0.5, 0.5},
	"extraDarkVulnerabilityCapPercent":          extraDarkVulnerabilityCapPercent,
	"durationMs":                                {durationMS},
	"curseChancePercent":                        {curseChancePercent},
	"curseDamagePerTickPercent":                 {curseDamagePerTickPercent},
	"curseTickMs":                               {curseTickMS},
	"curseDurationMs":                           {curseDurationMS},
	"curseFinalDamagePercent":                   {curseFinalDamagePercent},
	"curseMaxStacks":                            {curseMaxStacks},
}, newCard, initialCandidates, flashCandidates, "强酸体液")
