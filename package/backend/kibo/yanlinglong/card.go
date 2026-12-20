package yanlinglong

import "maple/combat"

type card struct{}

func newCard(int) combat.Attachment { return card{} }

func (card) OnEvent(ctx combat.Context, sig combat.Signal) {
	switch sig.Kind {
	case "battleStart":
		ctx.Buff(combat.Buff{Key: "yanlinglong.firstFang", Name: "先制之牙", Target: "self", KiboOnly: true,
			DefensePenetration: firstFangPercent / 100.0, DurationMS: firstFangDurationMS})
	case "hit":
		if sig.Slot == ctx.Slot() && sig.Action == combat.Kibo && sig.KiboContact == feathers/2+1 {
			ctx.KiboBurstOnce("fire", ctx.ConsumeMarks("fire", fireMarksConsumed))
		}
	}
}
