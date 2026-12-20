package yukuai

import (
	"maple/combat"
	"maple/kibo/factor"
)

func newCard() combat.Attachment {
	return factor.Passive{
		{Key: key, Name: name, Target: "self", KiboOnly: true, Requires: combat.BrokenTarget, Overlimit: overlimitPercent / 100.0},
	}
}
