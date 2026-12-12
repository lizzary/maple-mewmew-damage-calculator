package huangyuaerbi

import (
	"maple/kibo/factor/flash/chaofan"
	"maple/kibo/factor/flash/gancuililuo"
	"maple/kibo/factor/flash/lingqiaoconghui"
	"maple/kibo/factor/flash/xingyun"
	"maple/kibo/factor/flash/xinjirufen"
	"maple/kibo/factor/initial/liluo"
	"maple/kibo/factor/initial/wusi"
	"maple/kibo/public"
)

const (
	lightDamagePercent       = 15
	critDamagePercent        = 15
	durationMS               = 16_000
	wisdomChancePercent      = 20
	wisdomSkillDamagePercent = 20
)

var initialCandidates = []string{
	liluo.ID, // 利落
	wusi.ID,  // 无私
}

var flashCandidates = []string{
	gancuililuo.ID,     // 干脆利落
	lingqiaoconghui.ID, // 灵巧聪慧
	xinjirufen.ID,      // 心急如焚
	xingyun.ID,         // 幸运
	chaofan.ID,         // 超凡
}

var Definition = public.Definition("huangyuaerbi", "黄羽阿尔比", public.ActiveSkill{Name: "睿智勾拳", CooldownMS: 18_000}, "5星", map[string][]float64{
	"maxLightDamagePercent":       {916, 1099.5, 1374.5, 1649, 1832.5},
	"explosionLightDamagePercent": {610.8, 732.8, 916.4, 1099.6, 1221.6},
	"lightDamagePercent":          {lightDamagePercent},
	"critDamagePercent":           {critDamagePercent},
	"durationMs":                  {durationMS},
	"wisdomChancePercent":         {wisdomChancePercent},
	"wisdomSkillDamagePercent":    {wisdomSkillDamagePercent},
}, newCard, initialCandidates, flashCandidates, "聪慧眼神")
