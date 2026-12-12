package yemaoxiao

import (
	"maple/kibo/factor/flash/chaofan"
	"maple/kibo/factor/flash/gancuililuo"
	"maple/kibo/factor/flash/lingqiaoconghui"
	"maple/kibo/factor/flash/quanneng"
	"maple/kibo/factor/flash/wukongburu"
	"maple/kibo/factor/flash/xinjirufen"
	"maple/kibo/factor/initial/wenjian"
	"maple/kibo/factor/initial/xingdongpai"
	"maple/kibo/public"
)

const (
	baseDarkVulnerabilityPercent = 1.5
	slamsBeforeFinal             = 2
	durationMS                   = 16_000
	extraHitChancePercent        = 20
	extraHitDamagePercent        = 46
)

var extraDarkVulnerabilityCapPercent = []float64{7.5, 9, 11.3, 13.5, 15}

var initialCandidates = []string{
	wenjian.ID,     // 稳健
	xingdongpai.ID, // 行动派
}

var flashCandidates = []string{
	gancuililuo.ID,     // 干脆利落
	wukongburu.ID,      // 无孔不入
	lingqiaoconghui.ID, // 灵巧聪慧
	quanneng.ID,        // 全能
	xinjirufen.ID,      // 心急如焚
	chaofan.ID,         // 超凡
}

var Definition = public.Definition("yemaoxiao", "夜猫鸮", public.ActiveSkill{Name: "暗影下压", CooldownMS: 24_000}, "4星", map[string][]float64{
	"maxDarkDamagePerSlamPercent":                  {757.6, 909.2, 1136.4, 1364, 1515.2},
	"finalDarkDamagePercent":                       {820.9, 985.1, 1231.2, 1477.4, 1641.5},
	"baseDarkVulnerabilityPercent":                 {baseDarkVulnerabilityPercent},
	"extraDarkVulnerabilityPer100OverlimitPercent": {0.4, 0.5, 0.7, 0.8, 0.9},
	"extraDarkVulnerabilityCapPercent":             extraDarkVulnerabilityCapPercent,
	"slamsBeforeFinal":                             {slamsBeforeFinal},
	"durationMs":                                   {durationMS},
	"extraHitChancePercent":                        {extraHitChancePercent},
	"extraHitDamagePercent":                        {extraHitDamagePercent},
}, newCard, initialCandidates, flashCandidates, "撕裂之爪")
