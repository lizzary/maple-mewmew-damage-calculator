package yinbawa

import "maple/kibo/public"

const (
	performerAttackPercent = 16
	performerDurationMS    = 15000
	songTicks              = 5
	songIntervalMS         = 1000
)

var energyPercent = []float64{0.8, 1, 1.2, 1.4, 1.6}

// 风暴音域五档数值和演奏家的持续时间采用 BWIKI 音霸蛙图鉴。
var Definition = public.Definition("yinbawa", "音霸蛙", public.ActiveSkill{Name: "风暴音域", CooldownMS: 24_000}, "4星", map[string][]float64{
	"windEnergyPercentPerTick": energyPercent,
	"healPercentPerTick":       {1.6, 2, 2.4, 2.9, 3.3},
	"finalHealPercent":         {3.5, 4.2, 5.2, 6.3, 7},
	"performerAttackPercent":   {performerAttackPercent},
}, newCard, "演奏家")
