package shuiyanwei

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
	baseDefensePercent = 3.6
	tauntDurationMS    = 10_000
	durationMS         = 16_000
	kiboDefensePercent = 28
)

var extraDefenseCapPercent = []float64{18, 21.6, 27, 32.4, 36}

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

var Definition = public.Definition("shuiyanwei", "水岩卫", public.ActiveSkill{Name: "水波奔涌", CooldownMS: 18_000}, "5星", map[string][]float64{
	"maxWaterDamagePercent":            {188.4, 226.2, 282.6, 339.3, 376.8},
	"baseDefensePercent":               {baseDefensePercent},
	"extraDefensePer100DefensePercent": {1.8, 2.3, 2.9, 3.6, 4.1},
	"extraDefenseCapPercent":           extraDefenseCapPercent,
	"tauntDurationMs":                  {tauntDurationMS},
	"waterMarks":                       {1},
	"durationMs":                       {durationMS},
	"kiboDefensePercent":               {kiboDefensePercent},
}, newCard, initialCandidates, flashCandidates, "岩甲")
