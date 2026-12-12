package sencailingdie

import (
	"maple/kibo/factor/flash/chaofan"
	"maple/kibo/factor/flash/dalishi"
	"maple/kibo/factor/flash/quanneng"
	"maple/kibo/factor/flash/tufaqixiang"
	"maple/kibo/factor/flash/wukongburu"
	"maple/kibo/factor/flash/xingyun"
	"maple/kibo/factor/initial/ruibukedang"
	"maple/kibo/public"
)

const (
	baseOverlimitPercent = 4.5
	overlimitDurationMS  = 16000
	attackPerStack       = 3.4
	maxStacks            = 6
	attackDurationMS     = 30000
	entryBonusPercent    = 14
	entryDurationMS      = 16000
)

// The simulator assumes the butterfly's own overlimit reaches the extra bonus cap.
var extraOverlimitCap = []float64{30, 36, 45, 54, 60}

var initialCandidates = []string{
	ruibukedang.ID, // 锐不可当
}

var flashCandidates = []string{
	quanneng.ID,    // 全能
	wukongburu.ID,  // 无孔不入
	tufaqixiang.ID, // 突发奇想
	dalishi.ID,     // 大力士
	xingyun.ID,     // 幸运
	chaofan.ID,     // 超凡
}

var Definition = public.Definition("sencailingdie", "森彩灵蝶", public.ActiveSkill{Name: "幻惑之风", CooldownMS: 24_000}, "6星", map[string][]float64{
	"baseOverlimitPercent":            {baseOverlimitPercent},
	"extraOverlimitPer100Percent":     {1.2, 1.5, 1.9, 2.4, 2.6},
	"extraOverlimitCapPercent":        extraOverlimitCap,
	"maxWindDamagePercent":            {1551.2, 1861.6, 2327.2, 2792, 3102.4},
	"attackPercentPerStack":           {attackPerStack},
	"kiboEntryAttackPercent":          {entryBonusPercent},
	"kiboEntryBreakEfficiencyPercent": {entryBonusPercent},
	"kiboEntryDurationSeconds":        {entryDurationMS / 1000},
}, newCard, initialCandidates, flashCandidates, "机灵可爱", "活性磷粉")
