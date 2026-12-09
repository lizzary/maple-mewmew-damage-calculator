package keruixia

import "maple/kibo/public"

const (
	baseAttackPercent  = 1.5
	baseDefensePercent = 3.6
	tickMS             = 500
	ticks              = 15
)

var (
	extraAttackCap  = []float64{7.5, 9, 11.3, 13.5, 15}
	extraDefenseCap = []float64{18, 21.6, 27, 32.4, 36}
)

var Definition = public.Definition("keruixia", "柯瑞夏", public.ActiveSkill{Name: "丰收领域", CooldownMS: 24_000}, "8星", map[string][]float64{
	"baseAttackPercent":            {baseAttackPercent},
	"extraAttackCapPercent":        extraAttackCap,
	"extraAttackPer1000HPPercent":  {.2, .2, .3, .3, .4},
	"baseDefensePercent":           {baseDefensePercent},
	"extraDefenseCapPercent":       extraDefenseCap,
	"extraDefensePer1000HPPercent": {.4, .5, .7, .8, .9},
	"healKiboMaxHPPercentPerTick":  {.5, .6, .8, 1, 1.1},
	"reviveKiboBaseHPPercent":      {30},
	"selfGrowthPercentPerSecond":   {.6},
	"selfGrowthCapPercent":         {24},
}, newCard, "黄金永恒", "光合叶片")
