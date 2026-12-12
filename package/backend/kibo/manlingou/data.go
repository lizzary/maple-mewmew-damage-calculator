package manlingou

import (
	"maple/kibo/factor/flash/chaofan"
	"maple/kibo/factor/flash/dalishi"
	"maple/kibo/factor/flash/quanneng"
	"maple/kibo/factor/flash/tufaqixiang"
	"maple/kibo/factor/flash/wukongburu"
	"maple/kibo/factor/flash/xingyun"
	"maple/kibo/factor/initial/buqubunao"
	"maple/kibo/factor/initial/jianren"
	"maple/kibo/public"
)

const (
	hits              = 3
	woodMarksConsumed = 1
	bindDurationMS    = 3_000
)

var initialCandidates = []string{
	jianren.ID,   // 坚韧
	buqubunao.ID, // 不屈不挠
}

var flashCandidates = []string{
	quanneng.ID,    // 全能
	wukongburu.ID,  // 无孔不入
	tufaqixiang.ID, // 突发奇想
	dalishi.ID,     // 大力士
	xingyun.ID,     // 幸运
	chaofan.ID,     // 超凡
}

var Definition = public.Definition("manlingou", "蔓灵偶", public.ActiveSkill{Name: "繁生枝蔓", CooldownMS: 24_000}, "1星", map[string][]float64{
	"woodDamagePerHitPercent": {315.4, 378.5, 473.1, 567.7, 630.8},
	"hits":                    {hits},
	"woodMarksConsumed":       {woodMarksConsumed},
	"bindDurationMs":          {bindDurationMS},
	"energyRechargePercent":   {public.EnergyBodyPercent},
}, newCard, initialCandidates, flashCandidates, "能量体")
