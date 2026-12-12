package yukuai

import (
	"maple/combat"
	"maple/kibo/factor"
)

func newCard() combat.Attachment {
	return factor.Passive{
		{Key: key, Name: name, Target: "self", KiboOnly: true, Requires: combat.BrokenTarget, OverlimitDamage: overlimitDamagePercent / 100.0},
	}
}
