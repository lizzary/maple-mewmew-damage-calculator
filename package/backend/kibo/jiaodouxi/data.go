package jiaodouxi

import (
	"maple/kibo/factor/flash/chaofan"
	"maple/kibo/factor/flash/dalishi"
	"maple/kibo/factor/flash/quanneng"
	"maple/kibo/factor/flash/tufaqixiang"
	"maple/kibo/factor/flash/wukongburu"
	"maple/kibo/factor/flash/xingyun"
	"maple/kibo/factor/initial/wanqiangdouzhi"
	"maple/kibo/public"
)

const (
	bossAttackPercent = 10
	baseAttackPercent = 1.5
	durationMS        = 16000
)

var extraAttackCap = []float64{7.5, 9, 11.3, 13.5, 15}

var initialCandidates = []string{
	wanqiangdouzhi.ID, // 顽强斗志
}

var flashCandidates = []string{
	quanneng.ID,    // 全能
	wukongburu.ID,  // 无孔不入
	tufaqixiang.ID, // 突发奇想
	dalishi.ID,     // 大力士
	xingyun.ID,     // 幸运
	chaofan.ID,     // 超凡
}

var Definition = public.Definition("jiaodouxi", "角斗蜥", public.ActiveSkill{Name: "角斗重锤", CooldownMS: 24_000}, "6星", map[string][]float64{
	"maxEarthDamagePercent":          {1995.3, 2394.3, 2992.8, 3591.6, 3990.6},
	"baseAttackPercent":              {baseAttackPercent},
	"extraAttackPer100AttackPercent": {0.2, 0.3, 0.4, 0.5, 0.5},
	"extraAttackCapPercent":          extraAttackCap,
	"kiboAttackAgainstBossPercent":   {bossAttackPercent},
	"kiboAttackAgainstBrokenPercent": {public.HunterAttackPercent},
}, newCard, initialCandidates, flashCandidates, "角斗者", "资深猎手")
