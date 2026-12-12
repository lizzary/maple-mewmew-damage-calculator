package zhongyanti

import (
	"maple/kibo/factor/flash/chaofan"
	"maple/kibo/factor/flash/gancuililuo"
	"maple/kibo/factor/flash/lingqiaoconghui"
	"maple/kibo/factor/flash/quanneng"
	"maple/kibo/factor/flash/wukongburu"
	"maple/kibo/factor/flash/xinjirufen"
	"maple/kibo/factor/initial/wenjian"
	"maple/kibo/factor/initial/xingdongpai"
	"maple/kibo/public"
)

const (
	earthBreakTakenPercent     = 25
	durationMS                 = 16_000
	kiboBreakEfficiencyPercent = 30
	traitDurationMS            = 5_000
)

var initialCandidates = []string{
	xingdongpai.ID, // 行动派
	wenjian.ID,     // 稳健
}

var flashCandidates = []string{
	gancuililuo.ID,     // 干脆利落
	wukongburu.ID,      // 无孔不入
	lingqiaoconghui.ID, // 灵巧聪慧
	quanneng.ID,        // 全能
	xinjirufen.ID,      // 心急如焚
	chaofan.ID,         // 超凡
}

var Definition = public.Definition("zhongyanti", "重岩蹄", public.ActiveSkill{Name: "震袭连踏", CooldownMS: 18_000}, "4星", map[string][]float64{
	"maxEarthDamagePercent":      {976.2, 1171.5, 1464.3, 1757.1, 1952.4},
	"earthBreakTakenPercent":     {earthBreakTakenPercent},
	"durationMs":                 {durationMS},
	"kiboBreakEfficiencyPercent": {kiboBreakEfficiencyPercent},
	"traitDurationMs":            {traitDurationMS},
}, newCard, initialCandidates, flashCandidates, "铁蹄")
