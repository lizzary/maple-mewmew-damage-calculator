package hajia

import (
	"maple/kibo/factor/flash/chaofan"
	"maple/kibo/factor/flash/dalishi"
	"maple/kibo/factor/flash/quanneng"
	"maple/kibo/factor/flash/tufaqixiang"
	"maple/kibo/factor/flash/wukongburu"
	"maple/kibo/factor/flash/xingyun"
	"maple/kibo/factor/initial/yukuai"
	"maple/kibo/factor/initial/zhuanzhu"
	"maple/kibo/public"
)

const (
	windMarksConsumed = 1
	overlimitHits     = 1
)

// Wiki 500120，精确基础生命（属性 5），按奇波等级档位排列。
var baseHP = []float64{1221.32, 1734.32, 2305.08, 2875.84, 3445.84, 4016.6, 4587.36, 5158.12, 5728.12, 6298.88, 6869.64}

var initialCandidates = []string{
	yukuai.ID,   // 愉快
	zhuanzhu.ID, // 专注
}

var flashCandidates = []string{
	quanneng.ID,    // 全能
	wukongburu.ID,  // 无孔不入
	tufaqixiang.ID, // 突发奇想
	dalishi.ID,     // 大力士
	xingyun.ID,     // 幸运
	chaofan.ID,     // 超凡
}

var Definition = public.Definition("hajia", "哈加", public.ActiveSkill{Name: "哈加冲锋", CooldownMS: 24_000}, "2星", map[string][]float64{
	"maxWindDamagePercent": {1628.9, 1954.4, 2443, 2931.6, 3257.8},
	"windMarksConsumed":    {windMarksConsumed},
	"overlimitHits":        {overlimitHits},
	"baseHPByLevelTier":    baseHP,
	"lifeStealPercent":     {public.LifeStealPercent},
}, newCard, initialCandidates, flashCandidates, "野性撕咬")
