package xunlang

import (
	"maple/combat"
	"maple/kibo/factor"
)

func newCard(int) combat.Attachment {
	return factor.Passive{
		{Key: "xunlang.scent", Name: "猎手嗅觉", Target: "self", KiboOnly: true,
			Requires: combat.DOTTarget, Damage: kiboDamageAgainstDOTPercent / 100.0},
	}
}
