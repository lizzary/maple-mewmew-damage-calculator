package yanlinglong

import (
	"maple/combat"
	"maple/kibo/public"
)

type card struct{}

func newCard(int) combat.Attachment { return card{} }

func (card) OnEvent(ctx combat.Context, sig combat.Signal) {
	switch sig.Kind {
	case "battleStart":
		public.FirstFang(ctx)
	case "kibo":
		if sig.Slot == ctx.Slot() {
			ctx.ConsumeMarks("fire", fireMarksConsumed)
		}
	}
}
