package yinbawa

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
	performerAttackPercent = 2
	performerDurationMS    = 24_000
	performerMaxStacks     = 2
	songTicks              = 5
	songIntervalMS         = 1000
)

var energyPercent = []float64{0.8, 1, 1.2, 1.4, 1.6}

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

var Definition = public.Definition("yinbawa", "音霸蛙", public.ActiveSkill{Name: "风暴音域", CooldownMS: 24_000}, "4星", map[string][]float64{
	"windEnergyPercentPerTick": energyPercent,
	"healPercentPerTick":       {0.2, 0.3, 0.3, 0.4, 0.5},
	"finalHealPercent":         {0.5, 0.6, 0.7, 0.9, 1},
	"performerAttackPercent":   {performerAttackPercent},
	"performerMaxStacks":       {performerMaxStacks},
	"performerDurationMs":      {performerDurationMS},
}, newCard, initialCandidates, flashCandidates, "演奏家")
