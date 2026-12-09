package fengyishijiu

import "maple/kibo/public"

const (
	critPercent            = 5
	windDamagePercent      = 9
	selfPenetrationPercent = 18
)

var Definition = public.Definition("fengyishijiu", "风翼狮鹫", public.ActiveSkill{Name: "疾风圣羽", CooldownMS: 24_000}, "6星", map[string][]float64{
	"featherDamagePercent":          {377.8, 453.4, 566.7, 680.1, 755.6},
	"featherBlastPercent":           {252, 302.4, 377.7, 453.3, 503.7},
	"critRatePercent":               {critPercent},
	"windPressureDamagePercent":     {windDamagePercent},
	"selfDefensePenetrationPercent": {selfPenetrationPercent},
}, newCard, "风压", "天空领主")
