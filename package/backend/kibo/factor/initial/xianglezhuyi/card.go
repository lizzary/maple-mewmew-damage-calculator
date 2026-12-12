package xianglezhuyi

import (
	"maple/combat"
	"maple/kibo/factor"
)

func newCard() combat.Attachment {
	return factor.Passive{
		{Key: key, Name: name, Target: "self", KiboOnly: true, Defense: defensePercent / 100.0, Damage: damagePercent / 100.0},
	}
}
