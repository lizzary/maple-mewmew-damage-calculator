package chaodaoti

import (
	"maple/combat"
	"maple/kibo/factor"
)

func newCard() combat.Attachment {
	return factor.Passive{
		{Key: key, Name: name, Target: "self", KiboOnly: true, OverlimitFlat: overlimitFlat},
		{Key: key + ".wood", Name: name, Target: "self", KiboOnly: true, Element: "wood", Reduction: woodReductionPercent / 100.0},
		{Key: key + ".thunder", Name: name, Target: "self", KiboOnly: true, Element: "thunder", Reduction: thunderReductionPercent / 100.0},
	}
}
