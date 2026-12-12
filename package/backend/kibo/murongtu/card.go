package murongtu

import (
	"maple/combat"
	"maple/kibo/public"
)

func newCard(int) combat.Attachment {
	return &public.WarmHealer{Name: "紧急治疗", TickMS: tickMS, Ticks: ticks}
}
