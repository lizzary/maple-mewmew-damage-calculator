package yanjingjia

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
	baseOverlimitPercent     = 1.5
	durationMS               = 16_000
	overlimitPerStackPercent = 1.3
	maxStacks                = 10
	crystalDurationMS        = 30_000
)

var extraOverlimitCapPercent = []float64{7.5, 9, 11.3, 13.5, 15}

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

var Definition = public.Definition("yanjingjia", "炎晶甲", public.ActiveSkill{Name: "炎晶爆袭", CooldownMS: 24_000}, "4星", map[string][]float64{
	"fireShardDamagePercent":         {156.6, 187.9, 234.9, 281.9, 313.2},
	"baseOverlimitPercent":           {baseOverlimitPercent},
	"extraOverlimitPer1000HPPercent": {0.2, 0.2, 0.3, 0.3, 0.4},
	"extraOverlimitCapPercent":       extraOverlimitCapPercent,
	"shardCount":                     {12},
	"fireMarks":                      {1},
	"durationMs":                     {durationMS},
	"overlimitPerStackPercent":       {overlimitPerStackPercent},
	"maxStacks":                      {maxStacks},
	"crystalDurationMs":              {crystalDurationMS},
}, newCard, initialCandidates, flashCandidates, "蓄能结晶")
