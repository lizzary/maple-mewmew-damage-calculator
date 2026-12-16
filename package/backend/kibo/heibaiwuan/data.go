package heibaiwuan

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
	baseCritDamagePercent = 1.5
	teamCritRatePercent   = 9.5
)

var critDamageCapPercent = []float64{7.5, 9, 11.3, 13.5, 15}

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

var Definition = public.Definition("heibaiwuan", "黑白无安", public.ActiveSkill{Name: "摄灵领域", CooldownMS: 24_000}, "4星", map[string][]float64{
	"maxDomainDamagePercent":              {88.5, 106.2, 133, 159.3, 177},
	"baseCritDamagePercent":               {baseCritDamagePercent},
	"extraCritDamagePer10CritRatePercent": {.9, 1.1, 1.4, 1.7, 1.9},
	"extraCritDamageCapPercent":           critDamageCapPercent, // 沿用图鉴字段名，数值包含基础 1.5%。
	"teamCritRatePercent":                 {teamCritRatePercent},
	"darkMarks":                           {1},
}, newCard, initialCandidates, flashCandidates, "幽火")
