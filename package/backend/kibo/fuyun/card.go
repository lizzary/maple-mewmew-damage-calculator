package fuyun

import (
	"maple/combat"
	"maple/kibo/public"
)

func newCard(int) combat.Attachment {
	return &public.WarmHealer{Name: "绽源之云", Mark: "water", TickMS: tickMS, Ticks: ticks}
}
