package dulu

import (
	"maple/combat"
	"maple/kibo/public"
)

func newCard(int) combat.Attachment {
	return &public.WildBite{BaseHP: baseHP}
}
