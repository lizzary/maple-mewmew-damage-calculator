package jiaodouxi

import "maple/kibo/public"

const (
	baseAttackPercent = 1.5
	durationMS        = 16000
)

var extraAttackCap = []float64{7.5, 9, 11.3, 13.5, 15}

var Definition = public.Definition("jiaodouxi", "角斗蜥", public.ActiveSkill{Name: "角斗重锤", CooldownMS: 24_000}, "6星", map[string][]float64{
	"maxEarthDamagePercent":          {1995.3, 2394.3, 2992.8, 3591.6, 3990.6},
	"baseAttackPercent":              {baseAttackPercent},
	"extraAttackPer100AttackPercent": {0.2, 0.3, 0.4, 0.5, 0.5},
	"extraAttackCapPercent":          extraAttackCap,
	"kiboAttackAgainstBossPercent":   {10},
	"kiboAttackAgainstBrokenPercent": {15},
}, newCard, "角斗者", "资深猎手")
