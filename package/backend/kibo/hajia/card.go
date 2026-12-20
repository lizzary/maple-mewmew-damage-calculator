package hajia

import "maple/combat"

type card struct{}

func newCard(int) combat.Attachment { return card{} }

func (card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Slot != ctx.Slot() || sig.Kind != "hit" || !sig.Kibo {
		return
	}
	if sig.Damage > 0 && ctx.KiboHPFraction() < 1 {
		if hp := ctx.KiboStats().HP; hp > 0 {
			ctx.SetKiboHPFraction("野性撕咬", ctx.KiboHPFraction()+sig.Damage*lifeStealPercent/100/hp)
		}
	}
	if sig.Action == combat.Kibo && sig.KiboContact == 1 {
		ctx.KiboBurstOnce("wind", ctx.ConsumeMarks("wind", windMarksConsumed))
	}
}
