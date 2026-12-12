package xunlang

import (
	"maple/kibo/factor/flash/chaofan"
	"maple/kibo/factor/flash/dalishi"
	"maple/kibo/factor/flash/quanneng"
	"maple/kibo/factor/flash/tufaqixiang"
	"maple/kibo/factor/flash/wukongburu"
	"maple/kibo/factor/flash/xingyun"
	"maple/kibo/factor/initial/lingli"
	"maple/kibo/factor/initial/yonggan"
	"maple/kibo/public"
)

const (
	blades                      = 3
	tickMS                      = 500
	durationMS                  = 3_000
	kiboDamageAgainstDOTPercent = 14
)

var initialCandidates = []string{
	lingli.ID,  // 凌厉
	yonggan.ID, // 勇敢
}

var flashCandidates = []string{
	quanneng.ID,    // 全能
	wukongburu.ID,  // 无孔不入
	tufaqixiang.ID, // 突发奇想
	dalishi.ID,     // 大力士
	xingyun.ID,     // 幸运
	chaofan.ID,     // 超凡
}

var Definition = public.Definition("xunlang", "迅狼", public.ActiveSkill{Name: "迅风刃", CooldownMS: 18_000}, "3星", map[string][]float64{
	"windDamagePerTickPercent":    {58.2, 69.8, 87.3, 104.7, 116.3},
	"blades":                      {blades},
	"tickMs":                      {tickMS},
	"durationMs":                  {durationMS},
	"kiboDamageAgainstDOTPercent": {kiboDamageAgainstDOTPercent},
}, newCard, initialCandidates, flashCandidates, "猎手嗅觉")
