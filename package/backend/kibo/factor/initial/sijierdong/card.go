package sijierdong

import (
	"maple/combat"
	"maple/kibo/factor"
)

func newCard() combat.Attachment {
	return factor.Passive{
		{Key: key, Name: name, Target: "self", KiboOnly: true, Requires: combat.DOTTarget, Damage: damagePercent / 100.0},
	}
}
