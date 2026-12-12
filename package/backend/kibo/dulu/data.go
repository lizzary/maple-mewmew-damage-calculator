package dulu

import (
	"maple/kibo/factor/flash/chaofan"
	"maple/kibo/factor/flash/dalishi"
	"maple/kibo/factor/flash/quanneng"
	"maple/kibo/factor/flash/tufaqixiang"
	"maple/kibo/factor/flash/wukongburu"
	"maple/kibo/factor/flash/xingyun"
	"maple/kibo/factor/initial/congrong"
	"maple/kibo/factor/initial/jiejian"
	"maple/kibo/public"
)

// Wiki 500132，精确基础生命（属性 5），按奇波等级档位排列。
var baseHP = []float64{1179.538, 1674.988, 2226.222, 2777.456, 3327.956, 3879.19, 4430.424, 4981.658, 5532.158, 6083.392, 6634.626}

var initialCandidates = []string{
	jiejian.ID,  // 节俭
	congrong.ID, // 从容
}

var flashCandidates = []string{
	quanneng.ID,    // 全能
	wukongburu.ID,  // 无孔不入
	tufaqixiang.ID, // 突发奇想
	dalishi.ID,     // 大力士
	xingyun.ID,     // 幸运
	chaofan.ID,     // 超凡
}

var Definition = public.Definition("dulu", "嘟噜", public.ActiveSkill{Name: "一地嘟噜毛", CooldownMS: 24_000}, "1星", map[string][]float64{
	"maxEarthDamagePercent": {1221.6, 1465.8, 1832.4, 2199, 2443.2},
	"baseHPByLevelTier":     baseHP,
	"lifeStealPercent":      {public.LifeStealPercent},
}, newCard, initialCandidates, flashCandidates, "野性撕咬")
