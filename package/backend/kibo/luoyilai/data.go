package luoyilai

import "maple/kibo/public"

const (
	vulnerabilityPerHitPercent = 1.4
	maxStacks                  = 10
	durationMS                 = 24000
)

var Definition = public.Definition("luoyilai", "洛伊莱", public.ActiveSkill{Name: "光耀连袭", CooldownMS: 24_000}, "5星", map[string][]float64{
	"maxLightDamagePercent":           {410.4, 494.8, 619.6, 740.4, 824.8},
	"lightVulnerabilityPerHitPercent": {vulnerabilityPerHitPercent},
	"maxVulnerabilityStacks":          {maxStacks},
}, newCard, "神圣惩戒")
