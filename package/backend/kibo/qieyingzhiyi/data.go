package qieyingzhiyi

import (
	"maple/kibo/factor/flash/chaofan"
	"maple/kibo/factor/flash/dalishi"
	"maple/kibo/factor/flash/quanneng"
	"maple/kibo/factor/flash/tufaqixiang"
	"maple/kibo/factor/flash/wukongburu"
	"maple/kibo/factor/flash/xingyun"
	"maple/kibo/factor/initial/sijierdong"
	"maple/kibo/public"
)

const (
	woundCritDamagePercent = 22
	woundDurationMS        = 30_000
	diveHealPercent        = 100
)

const baseCritRatePercent = 1.5

var extraCritCap = []float64{7.5, 9, 11.3, 13.5, 15}

// 3217420: preciseBaseAttributes, HP (5) and attack (1), levels 1, 10 ... 100.
var baseHP = []float64{976.7346, 1386.9996, 1843.4574, 2299.9152, 2755.7652, 3212.223, 3668.6808, 4125.1386, 4580.9886, 5037.4464, 5493.9042}
var baseAttack = []float64{29.332, 55.7308, 99.7288, 158.3928, 250.7886, 340.2512, 428.2472, 517.7098, 617.4386, 717.1674, 806.63}

var initialCandidates = []string{
	sijierdong.ID, // 伺机而动
}

var flashCandidates = []string{
	quanneng.ID,    // 全能
	wukongburu.ID,  // 无孔不入
	tufaqixiang.ID, // 突发奇想
	dalishi.ID,     // 大力士
	xingyun.ID,     // 幸运
	chaofan.ID,     // 超凡
}

var Definition = public.Definition("qieyingzhiyi", "怯影之翼", public.ActiveSkill{Name: "暗影爪袭", CooldownMS: 24_000}, "6星", map[string][]float64{
	"baseHPByLevelTier":                baseHP,
	"baseAttackByLevelTier":            baseAttack,
	"woundDurationMs":                  {woundDurationMS},
	"baseCritRatePercent":              {baseCritRatePercent},
	"extraCritRatePer100AttackPercent": {.2, .3, .4, .5, .5},
	"extraCritRateCapPercent":          extraCritCap,
	"clawDamagePercent":                {501.6, 601.8, 752.4, 903, 1003.2},
	"diveDamagePercent":                {501.6, 602, 752.4, 902.8, 1003.2},
	"selfHealAttackPercent":            {diveHealPercent},
	"woundDamagePerSecondPercent":      {2},
	"woundCritDamagePercent":           {woundCritDamagePercent},
	"selfLifestealPercent":             {public.LifeStealPercent},
}, newCard, initialCandidates, flashCandidates, "影舞", "野性撕咬")
