package yanzongbazhu

import (
	"maple/combat"
	"maple/kibo/public"
)

type card struct{ burn public.HitDOT }

func newCard(int) combat.Attachment { return &card{burn: public.Ignition("yanzongbazhu.burn", 500814)} }
func (c *card) OnEvent(ctx combat.Context, sig combat.Signal) {
	c.burn.OnEvent(ctx, sig)
	if sig.Kind == "kibo" && sig.Slot == ctx.Slot() {
		ctx.Buff(combat.Buff{Key: "yanzongbazhu.breakTaken", Name: "架势被破坏效率提高·大", Target: "enemy", BreakTaken: breakTakenPercent / 100.0, DurationMS: durationMS})
	}
}
