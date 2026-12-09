package mokongqiu

import "maple/kibo/public"

const (
	baseOverlimitPercent = 1.5
	windDamagePercent    = 9
)

var extraOverlimitCap = []float64{7.5, 9, 11.3, 13.5, 15}

var Definition = public.Definition("mokongqiu", "摩空球", public.ActiveSkill{Name: "摩空速运", CooldownMS: 24_000}, "3星", map[string][]float64{
	"healKiboMaxHPPercent":            {4.2, 5, 6.3, 7.5, 8.4},
	"baseOverlimitPercent":            {baseOverlimitPercent},
	"overlimitPer100OverlimitPercent": {.4, .5, .7, .8, .9},
	"extraOverlimitCapPercent":        extraOverlimitCap,
	"windDamagePercent":               {windDamagePercent},
}, newCard, "风压")
