package rongyishu

import (
	"maple/combat"
	"maple/kibo/public"
)

type card struct{}

func newCard(int) combat.Attachment { return card{} }

func (card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Slot != ctx.Slot() {
		return
	}
	switch sig.Kind {
	case "equip":
		public.WarmFur(ctx, "rongyishu.fur")
	case "kibo":
		ctx.ConsumeMarks("thunder", thunderMarksConsumed)
	}
}
