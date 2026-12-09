package liaoyanchilong

import "maple/kibo/public"

var critRatePercent = []float64{8, 9.6, 12, 14.4, 16}
var critDamagePercent = []float64{15, 18, 22.5, 27, 30}

var Definition = public.Definition("liaoyanchilong", "燎焰炽龙", public.ActiveSkill{Name: "龙炎降世", CooldownMS: 18_000}, "6星", map[string][]float64{
	"critRatePercent":           critRatePercent,
	"critDamagePercent":         critDamagePercent,
	"impactFireDamagePercent":   {407.3, 488.5, 610.8, 733.1, 814.3},
	"breathFireDamagePercent":   {542.3, 651.7, 814.2, 977.7, 1086.1},
	"emberFireDamagePercent":    {407.3, 488.6, 610.7, 733.1, 814.4},
	"kiboPanelPercent":          {4.7},
	"specialDamagePercent":      {54},
	"specialLossPerCastPercent": {18},
}, newCard, "龙族血脉", "龙炎")
