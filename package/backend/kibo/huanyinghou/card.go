package huanyinghou

import (
	"maple/combat"
	"maple/kibo/public"
)

type card struct{ tail public.HitDOT }

func newCard(int) combat.Attachment {
	return &card{tail: public.HitDOT{Key: "huanyinghou.wound", Name: "钢尾·裂伤", OnCrit: true, Status: combat.WoundTarget, Seed: 500131, DurationMS: woundDurationMS}}
}

func (c *card) OnEvent(ctx combat.Context, sig combat.Signal) {
	c.tail.OnEvent(ctx, sig)
	if sig.Kind != "kibo" || sig.Slot != ctx.Slot() {
		return
	}
	ctx.Buff(combat.Buff{Key: "huanyinghou.crit", Name: "环影连击", Target: "self", KiboOnly: true,
		CritDamage: kiboCritDamagePercent / 100.0, DurationMS: durationMS})
	ctx.AddMarks("thunder", thunderMarks)
}
