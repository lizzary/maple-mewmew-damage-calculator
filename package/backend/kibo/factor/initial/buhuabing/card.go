package buhuabing

import (
	"maple/combat"
	"maple/kibo/factor"
)

func newCard() combat.Attachment {
	return factor.Passive{
		{Key: key + ".ice", Name: name, Target: "self", KiboOnly: true, Element: "ice", Damage: iceDamagePercent / 100.0},
		{Key: key + ".earth", Name: name, Target: "self", KiboOnly: true, Element: "earth", Damage: earthDamagePercent / 100.0},
	}
}
