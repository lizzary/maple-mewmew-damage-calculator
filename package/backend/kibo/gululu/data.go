package gululu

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
	slowPercent                  = 10
	baseDarkVulnerabilityPercent = 1.5
	hits                         = 3
	slowDurationMS               = 5_000
	durationMS                   = 16_000
	darkDamagePercent            = 14
	traitDurationMS              = 15_000
)

var extraDarkVulnerabilityCapPercent = []float64{7.5, 9, 11.3, 13.5, 15}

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

var Definition = public.Definition("gululu", "菇噜噜", public.ActiveSkill{Name: "菇噜噜噜", CooldownMS: 18_000}, "1星", map[string][]float64{
	"darkDamagePerHitPercent":                   {246.6, 296, 370, 444, 493.3},
	"slowPercent":                               {slowPercent},
	"baseDarkVulnerabilityPercent":              {baseDarkVulnerabilityPercent},
	"extraDarkVulnerabilityPer100AttackPercent": {0.2, 0.3, 0.4, 0.5, 0.5},
	"extraDarkVulnerabilityCapPercent":          extraDarkVulnerabilityCapPercent,
	"hits":                                      {hits},
	"slowDurationMs":                            {slowDurationMS},
	"durationMs":                                {durationMS},
	"darkDamagePercent":                         {darkDamagePercent},
	"traitDurationMs":                           {traitDurationMS},
}, newCard, initialCandidates, flashCandidates, "幽暗氛围")
