package rongxinbulini

import (
	"maple/kibo/factor/flash/chaofan"
	"maple/kibo/factor/flash/gancuililuo"
	"maple/kibo/factor/flash/lingqiaoconghui"
	"maple/kibo/factor/flash/xingyun"
	"maple/kibo/factor/flash/xinjirufen"
	"maple/kibo/factor/initial/xianglezhuyi"
	"maple/kibo/public"
)

const (
	attackPerHitPercent   = 0.8
	maxAttackStacks       = 20
	attackDurationSeconds = 16
	lightMarks            = 2
)

var initialCandidates = []string{
	xianglezhuyi.ID, // 享乐主义
}

var flashCandidates = []string{
	gancuililuo.ID,     // 干脆利落
	lingqiaoconghui.ID, // 灵巧聪慧
	xinjirufen.ID,      // 心急如焚
	xingyun.ID,         // 幸运
	chaofan.ID,         // 超凡
}

var Definition = public.Definition("rongxinbulini", "绒心布里尼", public.ActiveSkill{Name: "绒心炸弹", CooldownMS: 24_000}, "9星", map[string][]float64{
	"bombLightDamagePercent":       {33.3, 40, 50, 60, 66.7},
	"largeBombLightDamagePercent":  {200, 240, 300, 360, 400},
	"lightMarks":                   {lightMarks},
	"kiboDamageAgainstDarkPercent": {14},
	"kiboAttackPerHitPercent":      {attackPerHitPercent},
	"maxAttackStacks":              {maxAttackStacks},
	"attackDurationSeconds":        {attackDurationSeconds},
}, newCard, initialCandidates, flashCandidates, "辉瞳", "弹跳甜心")
