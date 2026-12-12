package feixinque

import (
	"maple/kibo/factor/flash/chaofan"
	"maple/kibo/factor/flash/dalishi"
	"maple/kibo/factor/flash/gancuililuo"
	"maple/kibo/factor/flash/tufaqixiang"
	"maple/kibo/factor/flash/yuanqimanman"
	"maple/kibo/factor/initial/buqubunao"
	"maple/kibo/factor/initial/jianren"
	"maple/kibo/public"
)

const (
	pickupWindowMS = 10_000
	ticks          = 5
	tickMS         = 1_000
)

var initialCandidates = []string{
	jianren.ID,   // 坚韧
	buqubunao.ID, // 不屈不挠
}

var flashCandidates = []string{
	yuanqimanman.ID, // 元气满满
	gancuililuo.ID,  // 干脆利落
	tufaqixiang.ID,  // 突发奇想
	dalishi.ID,      // 大力士
	chaofan.ID,      // 超凡
}

var Definition = public.Definition("feixinque", "飞信雀", public.ActiveSkill{Name: "医疗快递", CooldownMS: 24_000}, "4星", map[string][]float64{
	"healPerTickMaxHPPercent": {1.4, 1.7, 2.2, 2.6, 2.9},
	"pickupWindowMs":          {pickupWindowMS},
	"ticks":                   {ticks},
	"tickMs":                  {tickMS},
	"healingReceivedPercent":  {public.WarmthPercent},
}, newCard, initialCandidates, flashCandidates, "暖绒绒")
