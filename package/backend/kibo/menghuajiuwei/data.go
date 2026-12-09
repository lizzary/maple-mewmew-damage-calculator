package menghuajiuwei

import "maple/kibo/public"

const (
	bondPerCast           = 3
	maxBonds              = 9
	baseFirePercent       = .3
	extraFireCapPercent   = 3
	fullBondsBonusPercent = 5
	bondDurationMS        = 16000
)

var Definition = public.Definition("menghuajiuwei", "梦华九尾", public.ActiveSkill{Name: "绯霞炽炎", CooldownMS: 18_000}, "6星", map[string][]float64{
	"flameDamagePercent":              {180.9, 217.1, 271.4, 325.7, 361.8},
	"empoweredFlameDamagePercent":     {251.3, 301.5, 376.9, 452.3, 502.6},
	"baseFireDamagePerBondPercent":    {baseFirePercent},
	"extraFirePer100OverlimitPercent": {.2},
	"extraFireCapPerBondPercent":      {extraFireCapPercent},
	"fullBondsBonusPercent":           {fullBondsBonusPercent},
	"burnChancePercent":               {10},
	"burnDamagePerSecondPercent":      {4},
}, newCard, "引火体质", "缘聚")
