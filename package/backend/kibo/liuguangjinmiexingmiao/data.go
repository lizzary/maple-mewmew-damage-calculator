package liuguangjinmiexingmiao

import (
	"maple/kibo/factor/flash/chaofan"
	"maple/kibo/factor/flash/gancuililuo"
	"maple/kibo/factor/flash/lingqiaoconghui"
	"maple/kibo/factor/flash/xingyun"
	"maple/kibo/factor/flash/xinjirufen"
	"maple/kibo/factor/initial/lingli"
	"maple/kibo/public"
)

const (
	maxStacks               = 10
	durationMS              = 16000
	defenseReductionPercent = 1.6
)

var initialCandidates = []string{
	lingli.ID, // 凌厉
}

var flashCandidates = []string{
	gancuililuo.ID,     // 干脆利落
	lingqiaoconghui.ID, // 灵巧聪慧
	xinjirufen.ID,      // 心急如焚
	xingyun.ID,         // 幸运
	chaofan.ID,         // 超凡
}

var Definition = public.Definition("liuguangjinmiexingmiao", "流光烬灭星喵", public.ActiveSkill{Name: "流光烬灭", CooldownMS: 18_000}, "4星", map[string][]float64{
	"boltDamagePercent":               {44.6, 53.5, 66.9, 80.3, 89.2},
	"finalBoltDamagePercent":          {141.6, 170, 212.5, 255, 283.3},
	"defenseReductionPerStackPercent": {defenseReductionPercent}, "maxEmberStacks": {maxStacks},
	"baseBoltCount": {6}, "extraBoltsPerStack": {6}, "maxStarlightStacks": {2},
}, newCard, initialCandidates, flashCandidates, "星光")
