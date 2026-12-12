package chiyang

import (
	"maple/combat"
	"maple/kibo/factor"
)

func newCard() combat.Attachment {
	return factor.Passive{
		{Key: key + ".fire", Name: name, Target: "team", Unique: true, Element: "fire", Damage: fireDamagePercent / 100.0},
		{Key: key, Name: name, Target: "team", Unique: true, Attack: attackPercent / 100.0, CritRate: critRatePercent / 100.0},
	}
}
