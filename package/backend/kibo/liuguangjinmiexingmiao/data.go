package liuguangjinmiexingmiao

import "maple/kibo/public"

const (
	maxStacks               = 10
	durationMS              = 16000
	defenseReductionPercent = 1.6
)

var Definition = public.Definition("liuguangjinmiexingmiao", "流光烬灭星喵", public.ActiveSkill{Name: "流光烬灭", CooldownMS: 18_000}, "4星", map[string][]float64{
	"boltDamagePercent":               {44.6, 53.5, 66.9, 80.3, 89.2},
	"finalBoltDamagePercent":          {141.6, 170, 212.5, 255, 283.3},
	"defenseReductionPerStackPercent": {defenseReductionPercent}, "maxEmberStacks": {maxStacks},
	"baseBoltCount": {6}, "extraBoltsPerStack": {6}, "maxStarlightStacks": {2},
}, newCard, "星光")
