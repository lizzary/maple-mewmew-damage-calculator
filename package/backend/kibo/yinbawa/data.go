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
	performerAttackPercent = 16
	performerDurationMS    = 15000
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

// 风暴音域五档数值和演奏家的持续时间采用 BWIKI 音霸蛙图鉴。
var Definition = public.Definition("yinbawa", "音霸蛙", public.ActiveSkill{Name: "风暴音域", CooldownMS: 24_000}, "4星", map[string][]float64{
	"windEnergyPercentPerTick": energyPercent,
	"healPercentPerTick":       {1.6, 2, 2.4, 2.9, 3.3},
	"finalHealPercent":         {3.5, 4.2, 5.2, 6.3, 7},
	"performerAttackPercent":   {performerAttackPercent},
}, newCard, initialCandidates, flashCandidates, "演奏家")
