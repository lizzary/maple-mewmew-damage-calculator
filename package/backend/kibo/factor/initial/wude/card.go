package wude

import (
	"maple/combat"
	"maple/kibo/factor"
)

func newCard() combat.Attachment {
	return factor.Passive{
		{Key: key, Name: name, Target: "self", KiboOnly: true, CooldownReduction: cooldownReductionPercent / 100.0, CritRate: critRatePercent / 100.0},
	}
}
