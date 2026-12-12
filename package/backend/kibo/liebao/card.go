package liebao

import (
	"maple/combat"
	"maple/kibo/public"
)

func newCard(int) combat.Attachment {
	return &public.HitDOT{Key: "liebao.burn", Name: "引火体质·燃烧", Chance: burnChancePercent / 100.0,
		Seed: 500216, DurationMS: burnDurationMS}
}
