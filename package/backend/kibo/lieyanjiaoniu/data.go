package lieyanjiaoniu

import (
	"maple/kibo/factor/flash/chaofan"
	"maple/kibo/factor/flash/dalishi"
	"maple/kibo/factor/flash/quanneng"
	"maple/kibo/factor/flash/tufaqixiang"
	"maple/kibo/factor/flash/wukongburu"
	"maple/kibo/factor/flash/xingyun"
	"maple/kibo/factor/initial/danshi"
	"maple/kibo/factor/initial/yonggan"
	"maple/kibo/public"
)

const (
	baseAttackPercent = 0.9
	durationMS        = 16_000
)

var extraAttackCapPercent = []float64{4.5, 5.4, 6.8, 8.1, 9}

var initialCandidates = []string{
	yonggan.ID, // 勇敢
	danshi.ID,  // 胆识
}

var flashCandidates = []string{
	quanneng.ID,    // 全能
	wukongburu.ID,  // 无孔不入
	tufaqixiang.ID, // 突发奇想
	dalishi.ID,     // 大力士
	xingyun.ID,     // 幸运
	chaofan.ID,     // 超凡
}

var Definition = public.Definition("lieyanjiaoniu", "烈焰角牛", public.ActiveSkill{Name: "烈焰冲击", CooldownMS: 18_000}, "5星", map[string][]float64{
	"maxFireDamagePercent":           {1183.2, 1419.6, 1774.8, 2129.4, 2365.8},
	"baseAttackPercent":              {baseAttackPercent},
	"extraAttackPer100AttackPercent": {0.1, 0.2, 0.2, 0.3, 0.3},
	"extraAttackCapPercent":          extraAttackCapPercent,
	"durationMs":                     {durationMS},
	"kiboElementalDamagePercent":     {public.HornPercent},
}, newCard, initialCandidates, flashCandidates, "元素之角")
