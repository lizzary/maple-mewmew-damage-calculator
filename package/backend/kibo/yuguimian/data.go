package yuguimian

import (
	"maple/kibo/factor/flash/chaofan"
	"maple/kibo/factor/flash/gancuililuo"
	"maple/kibo/factor/flash/lingqiaoconghui"
	"maple/kibo/factor/flash/quanneng"
	"maple/kibo/factor/flash/wukongburu"
	"maple/kibo/factor/flash/xinjirufen"
	"maple/kibo/factor/initial/danshi"
	"maple/kibo/factor/initial/yonggan"
	"maple/kibo/public"
)

const (
	skillHits                    = 10
	darkBreakTakenPercent        = 25
	durationMS                   = 16_000
	kiboAttackPerStackPercent    = 0.5
	vulnerabilityPerStackPercent = 0.4
	erosionMaxStacks             = 10
	erosionDurationMS            = 10_000
	kiboCritDamagePerMarkPercent = 2.2
	maxMarks                     = 10
)

var initialCandidates = []string{
	yonggan.ID, // 勇敢
	danshi.ID,  // 胆识
}

var flashCandidates = []string{
	gancuililuo.ID,     // 干脆利落
	wukongburu.ID,      // 无孔不入
	lingqiaoconghui.ID, // 灵巧聪慧
	quanneng.ID,        // 全能
	xinjirufen.ID,      // 心急如焚
	chaofan.ID,         // 超凡
}

var Definition = public.Definition("yuguimian", "狱鬼面", public.ActiveSkill{Name: "狱火一闪", CooldownMS: 24_000}, "5星", map[string][]float64{
	"maxSlashDarkDamagePercent":     {732, 878.4, 1098, 1317.8, 1464.2},
	"maxExplosionDarkDamagePercent": {1098.1, 1317.7, 1647.1, 1976.9, 2196.5},
	"darkBreakTakenPercent":         {darkBreakTakenPercent},
	"skillHits":                     {skillHits},
	"durationMs":                    {durationMS},
	"kiboAttackPerStackPercent":     {kiboAttackPerStackPercent},
	"vulnerabilityPerStackPercent":  {vulnerabilityPerStackPercent},
	"erosionMaxStacks":              {erosionMaxStacks},
	"erosionDurationMs":             {erosionDurationMS},
	"kiboCritDamagePerMarkPercent":  {kiboCritDamagePerMarkPercent},
	"maxMarks":                      {maxMarks},
}, newCard, initialCandidates, flashCandidates, "暗焰侵蚀", "幽剑")
