package lanlingou

import (
	"maple/kibo/factor/flash/chaofan"
	"maple/kibo/factor/flash/gancuililuo"
	"maple/kibo/factor/flash/lingqiaoconghui"
	"maple/kibo/factor/flash/xingyun"
	"maple/kibo/factor/flash/xinjirufen"
	"maple/kibo/factor/initial/danshi"
	"maple/kibo/factor/initial/yonggan"
	"maple/kibo/public"
)

var initialCandidates = []string{
	yonggan.ID, // 勇敢
	danshi.ID,  // 胆识
}

var flashCandidates = []string{
	gancuililuo.ID,     // 干脆利落
	lingqiaoconghui.ID, // 灵巧聪慧
	xinjirufen.ID,      // 心急如焚
	xingyun.ID,         // 幸运
	chaofan.ID,         // 超凡
}

var Definition = public.Definition("lanlingou", "岚灵偶", public.ActiveSkill{Name: "激岚烈风", CooldownMS: 24_000}, "1星", map[string][]float64{
	"maxWindDamagePercent":  {1628.9, 1954.4, 2443, 2931.6, 3257.8},
	"windMarks":             {1},
	"energyRechargePercent": {public.EnergyBodyPercent},
}, newCard, initialCandidates, flashCandidates, "能量体")
