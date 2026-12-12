package menghuajiuwei

import (
	"maple/kibo/factor/flash/chaofan"
	"maple/kibo/factor/flash/gancuililuo"
	"maple/kibo/factor/flash/lingqiaoconghui"
	"maple/kibo/factor/flash/xingyun"
	"maple/kibo/factor/flash/xinjirufen"
	"maple/kibo/factor/initial/chiyang"
	"maple/kibo/public"
)

const (
	bondPerCast           = 3
	maxBonds              = 9
	baseFirePercent       = .3
	extraFireCapPercent   = 3
	fullBondsBonusPercent = 5
	bondDurationMS        = 16000
)

var initialCandidates = []string{
	chiyang.ID, // 炽阳
}

var flashCandidates = []string{
	gancuililuo.ID,     // 干脆利落
	lingqiaoconghui.ID, // 灵巧聪慧
	xinjirufen.ID,      // 心急如焚
	xingyun.ID,         // 幸运
	chaofan.ID,         // 超凡
}

var Definition = public.Definition("menghuajiuwei", "梦华九尾", public.ActiveSkill{Name: "绯霞炽炎", CooldownMS: 18_000}, "6星", map[string][]float64{
	"flameDamagePercent":              {180.9, 217.1, 271.4, 325.7, 361.8},
	"empoweredFlameDamagePercent":     {251.3, 301.5, 376.9, 452.3, 502.6},
	"baseFireDamagePerBondPercent":    {baseFirePercent},
	"extraFirePer100OverlimitPercent": {.2},
	"extraFireCapPerBondPercent":      {extraFireCapPercent},
	"fullBondsBonusPercent":           {fullBondsBonusPercent},
	"burnChancePercent":               {public.BurnChancePercent},
	"burnDamagePerSecondPercent":      {4},
}, newCard, initialCandidates, flashCandidates, "引火体质", "缘聚")
