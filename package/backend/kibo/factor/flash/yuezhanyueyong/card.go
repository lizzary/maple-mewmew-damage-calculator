package yuezhanyueyong

import "maple/combat"

type card struct{ stacks int }

func newCard() combat.Attachment { return &card{} }

func (c *card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Slot != ctx.Slot() || (sig.Kind != "kibo" && sig.Kind != combat.KiboSkill) {
		return
	}
	if !ctx.HasBuff(key) {
		c.stacks = 0
	}
	c.stacks = min(maxStacks, c.stacks+1)
	ctx.Buff(combat.Buff{Key: key, Name: name, Target: "self", PartnerOnly: true, CritDamage: float64(c.stacks) * critDamagePercent / 100, DurationMS: durationMS})
}
