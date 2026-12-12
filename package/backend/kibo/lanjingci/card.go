package lanjingci

import (
	"maple/combat"
	"maple/kibo/factor"
)

type card struct {
	reduction float64
	crystal   factor.Stacks
}

func newCard(level int) combat.Attachment {
	return &card{reduction: (baseAttackReductionPercent + extraAttackReductionCapPercent[level-1]) / 100}
}

func (c *card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Slot != ctx.Slot() || (sig.Kind != "kibo" && sig.Kind != combat.KiboSkill) {
		return
	}
	if sig.Kind == "kibo" {
		ctx.Buff(combat.Buff{Key: "lanjingci.blue", Name: "蓝结晶", Target: "enemy",
			Attack: -c.reduction, DurationMS: durationMS})
	}
	stacks := c.crystal.Add(ctx.Now(), maxStacks, crystalDurationMS)
	ctx.Buff(combat.Buff{Key: "lanjingci.crystal", Name: "蓄能结晶", Target: "team",
		Overlimit: stacks * overlimitPerStackPercent / 100, DurationMS: crystalDurationMS})
}
