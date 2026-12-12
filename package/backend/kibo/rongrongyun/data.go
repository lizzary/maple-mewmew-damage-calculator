package rongrongyun

import (
	"maple/kibo/factor/flash/chaofan"
	"maple/kibo/factor/flash/dalishi"
	"maple/kibo/factor/flash/gancuililuo"
	"maple/kibo/factor/flash/tufaqixiang"
	"maple/kibo/factor/flash/yuanqimanman"
	"maple/kibo/factor/initial/boai"
	"maple/kibo/factor/initial/wenrou"
	"maple/kibo/public"
)

const (
	tickMS           = 1_500
	moveSpeedPercent = 10
	ticks            = 3
	durationMS       = 16_000
)

var initialCandidates = []string{
	wenrou.ID, // 温柔
	boai.ID,   // 博爱
}

var flashCandidates = []string{
	yuanqimanman.ID, // 元气满满
	gancuililuo.ID,  // 干脆利落
	tufaqixiang.ID,  // 突发奇想
	dalishi.ID,      // 大力士
	chaofan.ID,      // 超凡
}

var Definition = public.Definition("rongrongyun", "绒绒云", public.ActiveSkill{Name: "风绒守护", CooldownMS: 24_000}, "4星", map[string][]float64{
	"healPerTickMaxHPPercent": {2.4, 2.8, 3.6, 4.3, 4.7},
	"moveSpeedPercent":        {moveSpeedPercent},
	"tickMs":                  {tickMS},
	"ticks":                   {ticks},
	"durationMs":              {durationMS},
	"healingReceivedPercent":  {public.WarmthPercent},
}, newCard, initialCandidates, flashCandidates, "暖绒绒")
