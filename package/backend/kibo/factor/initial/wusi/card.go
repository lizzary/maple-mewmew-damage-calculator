package wusi

import (
	"maple/combat"
	"maple/kibo/factor"
)

func newCard() combat.Attachment {
	return factor.Passive{
		{Key: key, Name: name, Target: "self", KiboOnly: true, CritRate: critRatePercent / 100.0, OverlimitCritRate: overlimitCritRatePercent / 100.0},
		{Key: key + ".team", Name: name, Target: "team", BreakEfficiency: breakEfficiencyPercent / 100.0},
	}
}
