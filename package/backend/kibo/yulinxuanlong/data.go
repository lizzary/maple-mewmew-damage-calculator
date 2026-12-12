package yulinxuanlong

import (
	"maple/kibo/factor/flash/chaofan"
	"maple/kibo/factor/flash/gancuililuo"
	"maple/kibo/factor/flash/lingqiaoconghui"
	"maple/kibo/factor/flash/xingyun"
	"maple/kibo/factor/flash/xinjirufen"
	"maple/kibo/factor/initial/chaodaoti"
	"maple/kibo/public"
)

const (
	crystals                                    = 10
	maxBeams                                    = 13
	iceMarks                                    = 1
	baseIceVulnerabilityPercent                 = 0.5
	extraIceVulnerabilityPer100OverlimitPercent = 0.2
	extraIceVulnerabilityCapPercent             = 2.7
	maxStacks                                   = 5
	durationMS                                  = 16_000
	freezeDurationMS                            = 2_000
	freezeCooldownMS                            = 30_000
	dragonBloodPercent                          = 4.7
)

var initialCandidates = []string{
	chaodaoti.ID, // 超导体
}

var flashCandidates = []string{
	gancuililuo.ID,     // 干脆利落
	lingqiaoconghui.ID, // 灵巧聪慧
	xinjirufen.ID,      // 心急如焚
	xingyun.ID,         // 幸运
	chaofan.ID,         // 超凡
}

var Definition = public.Definition("yulinxuanlong", "玉鳞玄龙", public.ActiveSkill{Name: "冰华乱舞", CooldownMS: 24_000}, "8星", map[string][]float64{
	"iceDamagePercent":            {285, 342, 427.6, 513.1, 570.1},
	"iceDamagePerBeamPercent":     {131.6, 157.9, 197.3, 236.8, 263.1},
	"explosionIceDamagePercent":   {855.1, 1026.1, 1282.7, 1539.2, 1710.2},
	"crystals":                    {crystals},
	"maxBeams":                    {maxBeams},
	"iceMarks":                    {iceMarks},
	"baseIceVulnerabilityPercent": {baseIceVulnerabilityPercent},
	"extraIceVulnerabilityPer100OverlimitPercent": {extraIceVulnerabilityPer100OverlimitPercent},
	"extraIceVulnerabilityCapPercent":             {extraIceVulnerabilityCapPercent},
	"maxStacks":                                   {maxStacks},
	"durationMs":                                  {durationMS},
	"freezeDurationMs":                            {freezeDurationMS},
	"freezeCooldownMs":                            {freezeCooldownMS},
	"dragonBloodPercent":                          {dragonBloodPercent},
}, newCard, initialCandidates, flashCandidates, "极寒王威", "龙族血脉")
