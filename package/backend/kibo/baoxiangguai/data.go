package baoxiangguai

import (
	"maple/kibo/factor/flash/chaofan"
	"maple/kibo/factor/flash/gancuililuo"
	"maple/kibo/factor/flash/lingqiaoconghui"
	"maple/kibo/factor/flash/xingyun"
	"maple/kibo/factor/flash/xinjirufen"
	"maple/kibo/factor/initial/congrong"
	"maple/kibo/factor/initial/jiejian"
	"maple/kibo/public"
)

const (
	vulnerabilityDurationMS = 10_000 // 500602018

	baseDarkVulnerabilityPercent    = 1.5
	poisonDamagePerTickPercent      = 0.4
	mistDurationMS                  = 5_000
	mistTickMS                      = 500
	extraHitAfterMS                 = 3_000
	poisonDefensePenetrationPercent = 100
	poisonTickMS                    = 1_000
	poisonDurationMS                = 30_000
	poisonMaxStacks                 = 9
	kiboAttackPercent               = 10
	traitDurationMS                 = 15_000
)

var extraDarkVulnerabilityCapPercent = []float64{7.5, 9, 11.3, 13.5, 15}

var initialCandidates = []string{
	jiejian.ID,  // 节俭
	congrong.ID, // 从容
}

var flashCandidates = []string{
	gancuililuo.ID,     // 干脆利落
	lingqiaoconghui.ID, // 灵巧聪慧
	xinjirufen.ID,      // 心急如焚
	xingyun.ID,         // 幸运
	chaofan.ID,         // 超凡
}

var Definition = public.Definition("baoxiangguai", "宝箱怪", public.ActiveSkill{Name: "幽幽雾气", CooldownMS: 24_000}, "3星", map[string][]float64{
	"darkDamagePerTickPercent":                  {76.2, 91.5, 114.3, 137.2, 152.5},
	"baseDarkVulnerabilityPercent":              {baseDarkVulnerabilityPercent},
	"extraDarkVulnerabilityPer100AttackPercent": {0.2, 0.3, 0.4, 0.5, 0.5},
	"extraDarkVulnerabilityCapPercent":          extraDarkVulnerabilityCapPercent,
	"extraDarkDamagePercent":                    {148, 177.6, 222, 266.4, 296},
	"poisonDamagePerTickPercent":                {poisonDamagePerTickPercent},
	"vulnerabilityDurationMs":                   {vulnerabilityDurationMS},
	"mistDurationMs":                            {mistDurationMS},
	"mistTickMs":                                {mistTickMS},
	"extraHitAfterMs":                           {extraHitAfterMS},
	"poisonDefensePenetrationPercent":           {poisonDefensePenetrationPercent},
	"poisonTickMs":                              {poisonTickMS},
	"poisonDurationMs":                          {poisonDurationMS},
	"poisonMaxStacks":                           {poisonMaxStacks},
	"kiboAttackPercent":                         {kiboAttackPercent},
	"traitDurationMs":                           {traitDurationMS},
}, newCard, initialCandidates, flashCandidates, "逆向转化")
