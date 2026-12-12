package manlingou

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
		public.EnergyBody(ctx)
	case "kibo":
		if ctx.ConsumeMarks("wood", woodMarksConsumed) > 0 {
			ctx.Buff(combat.Buff{Key: "manlingou.bind", Name: "束缚", Target: "enemy", DurationMS: bindDurationMS})
		}
	}
}
