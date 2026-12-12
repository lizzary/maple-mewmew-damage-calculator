package caiji

import "maple/combat"

type card struct{}

func newCard(int) combat.Attachment { return card{} }

func (card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Kind != "kibo" || sig.Slot != ctx.Slot() {
		return
	}
	ctx.AddMarks("wood", 1)
	ctx.SetKiboHPFraction("大叶植物", ctx.KiboHPFraction()+kiboHealMaxHPPercent/100.0)
	ctx.Buff(combat.Buff{Key: "caiji.leaf", Name: "大叶植物", Target: "self", KiboOnly: true,
		Attack: kiboAttackPercent / 100.0, DurationMS: durationMS})
}
