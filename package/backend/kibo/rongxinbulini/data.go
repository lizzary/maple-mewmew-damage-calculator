package rongxinbulini

import "maple/kibo/public"

var Definition = public.Definition("rongxinbulini", "绒心布里尼", public.ActiveSkill{Name: "绒心炸弹", CooldownMS: 24_000}, "9星", map[string][]float64{
	"bombLightDamagePercent":       {33.3, 40, 50, 60, 66.7},
	"largeBombLightDamagePercent":  {200, 240, 300, 360, 400},
	"lightMarks":                   {2},
	"kiboDamageAgainstDarkPercent": {14},
	"kiboAttackPerHitPercent":      {0.8},
	"maxAttackStacks":              {20},
	"attackDurationSeconds":        {16},
}, newCard, "辉瞳", "弹跳甜心")
