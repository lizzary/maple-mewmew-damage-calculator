package xiaomianfu

import (
	"maple/kibo/factor/flash/chaofan"
	"maple/kibo/factor/flash/gancuililuo"
	"maple/kibo/factor/flash/lingqiaoconghui"
	"maple/kibo/factor/flash/xingyun"
	"maple/kibo/factor/flash/xinjirufen"
	"maple/kibo/factor/initial/laladui"
	"maple/kibo/factor/initial/xietiao"
	"maple/kibo/public"
)

const (
	baseAttackPercent         = 0.9
	durationMS                = 16_000
	darkMarks                 = 1
	curseChancePercent        = 30
	curseDamagePerTickPercent = 4
	curseTickMS               = 2_000
	curseDurationMS           = 10_000
	curseFinalDamagePercent   = 12
	curseMaxStacks            = 1
)

var extraAttackCapPercent = []float64{4.5, 5.4, 6.8, 8.1, 9}

var initialCandidates = []string{
	laladui.ID, // 啦啦队
	xietiao.ID, // 协调
}

var flashCandidates = []string{
	gancuililuo.ID,     // 干脆利落
	lingqiaoconghui.ID, // 灵巧聪慧
	xinjirufen.ID,      // 心急如焚
	xingyun.ID,         // 幸运
	chaofan.ID,         // 超凡
}

var Definition = public.Definition("xiaomianfu", "笑面蝠", public.ActiveSkill{Name: "汹涌音波", CooldownMS: 18_000}, "4星", map[string][]float64{
	"maxDarkDamagePercent":           {147.3, 177.2, 221.3, 265.4, 294.6},
	"baseAttackPercent":              {baseAttackPercent},
	"extraAttackPer100AttackPercent": {0.1, 0.2, 0.2, 0.3, 0.3},
	"extraAttackCapPercent":          extraAttackCapPercent,
	"durationMs":                     {durationMS},
	"darkMarks":                      {darkMarks},
	"curseChancePercent":             {curseChancePercent},
	"curseDamagePerTickPercent":      {curseDamagePerTickPercent},
	"curseTickMs":                    {curseTickMS},
	"curseDurationMs":                {curseDurationMS},
	"curseFinalDamagePercent":        {curseFinalDamagePercent},
	"curseMaxStacks":                 {curseMaxStacks},
}, newCard, initialCandidates, flashCandidates, "强酸体液")
