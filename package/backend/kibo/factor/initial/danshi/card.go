package danshi

import (
	"maple/combat"
	"maple/kibo/factor"
)

func newCard() combat.Attachment {
	return factor.Passive{
		{Key: key, Name: name, Target: "self", KiboOnly: true, Action: combat.Kibo, CritRate: critRatePercent / 100.0, CritDamage: critDamagePercent / 100.0},
	}
}
