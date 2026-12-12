package qiurishouwangzhe

import (
	"maple/kibo/factor/flash/chaofan"
	"maple/kibo/factor/flash/dalishi"
	"maple/kibo/factor/flash/quanneng"
	"maple/kibo/factor/flash/tufaqixiang"
	"maple/kibo/factor/flash/wukongburu"
	"maple/kibo/factor/flash/xingyun"
	"maple/kibo/factor/initial/fenfa"
	"maple/kibo/factor/initial/lingli"
	"maple/kibo/public"
)

const (
	earthVulnerabilityPercent = 4.5
	durationMS                = 16_000
	kiboCritDamagePercent     = 22
)

var initialCandidates = []string{
	lingli.ID, // 凌厉
	fenfa.ID,  // 奋发
}

var flashCandidates = []string{
	quanneng.ID,    // 全能
	wukongburu.ID,  // 无孔不入
	tufaqixiang.ID, // 突发奇想
	dalishi.ID,     // 大力士
	xingyun.ID,     // 幸运
	chaofan.ID,     // 超凡
}

var Definition = public.Definition("qiurishouwangzhe", "秋日守望者", public.ActiveSkill{Name: "镰舞风暴", CooldownMS: 24_000}, "4星", map[string][]float64{
	"maxEarthSpinDamagePercent":  {977.4, 1173, 1465.8, 1759.2, 1954.8},
	"maxEarthSlashDamagePercent": {814.5, 977.4, 1221.5, 1466, 1628.9},
	"earthVulnerabilityPercent":  {earthVulnerabilityPercent},
	"durationMs":                 {durationMS},
	"kiboCritDamagePercent":      {kiboCritDamagePercent},
}, newCard, initialCandidates, flashCandidates, "心眼")
