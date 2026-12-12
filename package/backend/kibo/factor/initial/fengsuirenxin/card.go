package fengsuirenxin

import (
	"maple/combat"
	"maple/kibo/factor"
)

func newCard() combat.Attachment {
	return factor.Passive{
		{Key: key, Name: name, Target: "team", Unique: true, HealingReceived: healingReceivedPercent / 100.0},
	}
}
