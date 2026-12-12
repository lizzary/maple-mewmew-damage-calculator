package fuyun

import (
	"maple/kibo/factor/flash/chaofan"
	"maple/kibo/factor/flash/dalishi"
	"maple/kibo/factor/flash/gancuililuo"
	"maple/kibo/factor/flash/tufaqixiang"
	"maple/kibo/factor/flash/yuanqimanman"
	"maple/kibo/factor/initial/lixing"
	"maple/kibo/factor/initial/naixin"
	"maple/kibo/public"
)

const (
	ticks  = 5
	tickMS = 2_000
)

var initialCandidates = []string{
	lixing.ID, // 理性
	naixin.ID, // 耐心
}

var flashCandidates = []string{
	yuanqimanman.ID, // 元气满满
	gancuililuo.ID,  // 干脆利落
	tufaqixiang.ID,  // 突发奇想
	dalishi.ID,      // 大力士
	chaofan.ID,      // 超凡
}

var Definition = public.Definition("fuyun", "浮云", public.ActiveSkill{Name: "绽源之云", CooldownMS: 24_000}, "5星", map[string][]float64{
	"healPerTickMaxHPPercent": {0.4, 0.5, 0.6, 0.8, 0.9},
	"waterMarks":              {1},
	"healingReceivedPercent":  {public.WarmthPercent},
	"ticks":                   {ticks},
	"tickMs":                  {tickMS},
}, newCard, initialCandidates, flashCandidates, "暖绒绒")
