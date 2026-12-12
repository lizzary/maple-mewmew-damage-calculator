package tingyushou

import (
	"maple/kibo/factor/flash/chaofan"
	"maple/kibo/factor/flash/gancuililuo"
	"maple/kibo/factor/flash/lingqiaoconghui"
	"maple/kibo/factor/flash/xingyun"
	"maple/kibo/factor/flash/xinjirufen"
	"maple/kibo/factor/initial/kailang"
	"maple/kibo/factor/initial/kaixinguo"
	"maple/kibo/public"
)

const (
	vulnerabilityPercent = 4
	affinityPercent      = 7
	durationMS           = 16000
)

var initialCandidates = []string{
	kaixinguo.ID, // 开心果
	kailang.ID,   // 开朗
}

var flashCandidates = []string{
	gancuililuo.ID,     // 干脆利落
	lingqiaoconghui.ID, // 灵巧聪慧
	xinjirufen.ID,      // 心急如焚
	xingyun.ID,         // 幸运
	chaofan.ID,         // 超凡
}

var Definition = public.Definition("tingyushou", "霆羽兽", public.ActiveSkill{Name: "雷霆闪击", CooldownMS: 24_000}, "5星", map[string][]float64{
	"thunderDashDamagePercent":            {115.1, 138.1, 172.7, 207.2, 230.2},
	"dashCount":                           {3},
	"maxThunderChannelDamagePercent":      {805.9, 966.9, 1208.7, 1450.3, 1611.5},
	"vulnerabilityPercent":                {vulnerabilityPercent},
	"thunderMarks":                        {1},
	"kiboElementalDamagePercent":          {affinityPercent},
	"kiboElementalDamageReductionPercent": {affinityPercent},
}, newCard, initialCandidates, flashCandidates, "元素亲和")
