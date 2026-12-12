package rongyanqiu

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
	baseDefensePercent       = 3.6
	hits                     = 3
	durationMS               = 16_000
	fieldDurationMS          = 10_000
	fieldTickMS              = 1_000
	kiboDefensePercent       = 18
	burnChancePercent        = 10
	burnDamagePerTickPercent = 4
	burnTickMS               = 1_000
	burnDurationMS           = 16_000
)

var extraDefenseCapPercent = []float64{18, 21.6, 27, 32.4, 36}

var initialCandidates = []string{
	xietiao.ID, // 协调
	laladui.ID, // 啦啦队
}

var flashCandidates = []string{
	gancuililuo.ID,     // 干脆利落
	lingqiaoconghui.ID, // 灵巧聪慧
	xinjirufen.ID,      // 心急如焚
	xingyun.ID,         // 幸运
	chaofan.ID,         // 超凡
}

var Definition = public.Definition("rongyanqiu", "熔岩犰", public.ActiveSkill{Name: "炽火陨星", CooldownMS: 18_000}, "4星", map[string][]float64{
	"fireDamagePerHitPercent":          {139.4, 167.3, 209.1, 250.9, 278.8},
	"baseDefensePercent":               {baseDefensePercent},
	"extraDefensePer100DefensePercent": {1.8, 2.3, 2.9, 3.6, 4.1},
	"extraDefenseCapPercent":           extraDefenseCapPercent,
	"fireDamagePerTickPercent":         {69.7, 83.6, 104.5, 125.4, 139.4},
	"hits":                             {hits},
	"durationMs":                       {durationMS},
	"fieldDurationMs":                  {fieldDurationMS},
	"fieldTickMs":                      {fieldTickMS},
	"kiboDefensePercent":               {kiboDefensePercent},
	"burnChancePercent":                {burnChancePercent},
	"burnDamagePerTickPercent":         {burnDamagePerTickPercent},
	"burnTickMs":                       {burnTickMS},
	"burnDurationMs":                   {burnDurationMS},
}, newCard, initialCandidates, flashCandidates, "燃火外壳")
