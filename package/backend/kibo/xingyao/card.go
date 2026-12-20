package xingyao

import "maple/combat"

type card struct{}

func newCard(int) combat.Attachment { return card{} }

func (card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Slot != ctx.Slot() {
		return
	}
	switch sig.Kind {
	case "equip":
		ctx.Buff(combat.Buff{Key: "xingyao.water", Name: "蓄水喉", Target: "self", KiboOnly: true,
			Element: "water", Damage: kiboWaterDamagePercent / 100.0})
	case "hit":
		if sig.Kibo && sig.Action == combat.Kibo && sig.KiboContact == jets+jetPulses+1 {
			ctx.KiboBurstOnce("water", ctx.ConsumeMarks("water", waterMarksConsumed))
		}
	}
}
