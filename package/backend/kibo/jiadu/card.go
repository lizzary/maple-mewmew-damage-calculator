package jiadu

import (
	"maple/combat"
	"maple/kibo/public"
)

type card struct{ defense float64 }

func newCard(level int) combat.Attachment {
	return card{defense: (baseDefensePercent + extraDefenseCapPercent[level-1]) / 100}
}

func (c card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Slot != ctx.Slot() {
		return
	}
	switch sig.Kind {
	case "equip":
		public.ThickFur(ctx)
	case "kibo":
		ctx.Buff(combat.Buff{Key: "jiadu.defense", Name: "援护之域", Target: "team", Defense: c.defense, DurationMS: durationMS})
		ctx.AddMarks("earth", earthMarks)
	}
}
