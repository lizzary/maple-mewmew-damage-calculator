package shuanglingou

import (
	"maple/kibo/factor/flash/chaofan"
	"maple/kibo/factor/flash/dalishi"
	"maple/kibo/factor/flash/quanneng"
	"maple/kibo/factor/flash/tufaqixiang"
	"maple/kibo/factor/flash/wukongburu"
	"maple/kibo/factor/flash/xingyun"
	"maple/kibo/factor/initial/jiejian"
	"maple/kibo/factor/initial/lingli"
	"maple/kibo/public"
)

const (
	iceVulnerabilityPercent = 4.5
	durationMS              = 16_000
)

var initialCandidates = []string{
	lingli.ID,  // 凌厉
	jiejian.ID, // 节俭
}

var flashCandidates = []string{
	quanneng.ID,    // 全能
	wukongburu.ID,  // 无孔不入
	tufaqixiang.ID, // 突发奇想
	dalishi.ID,     // 大力士
	xingyun.ID,     // 幸运
	chaofan.ID,     // 超凡
}

var Definition = public.Definition("shuanglingou", "霜灵偶", public.ActiveSkill{Name: "霜灵寒域", CooldownMS: 24_000}, "1星", map[string][]float64{
	"iceDamagePercent":        {1550.5, 1860.5, 2325.7, 2790.8, 3100.9},
	"iceVulnerabilityPercent": {iceVulnerabilityPercent},
	"iceMarks":                {1},
	"durationMs":              {durationMS},
	"energyRechargePercent":   {public.EnergyBodyPercent},
}, newCard, initialCandidates, flashCandidates, "能量体")
