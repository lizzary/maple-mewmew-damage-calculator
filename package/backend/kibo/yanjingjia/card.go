package yanjingjia

import (
	"maple/combat"
	"maple/kibo/factor"
)

type card struct {
	overlimit float64
	crystal   factor.Stacks
}

func newCard(level int) combat.Attachment {
	return &card{overlimit: (baseOverlimitPercent + extraOverlimitCapPercent[level-1]) / 100}
}

func (c *card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Slot != ctx.Slot() || (sig.Kind != "kibo" && sig.Kind != combat.KiboSkill) {
		return
	}
	if sig.Kind == "kibo" {
		ctx.Buff(combat.Buff{Key: "yanjingjia.overlimit", Name: "炎晶爆袭", Target: "team", OwnerElement: "fire",
			Overlimit: c.overlimit, DurationMS: durationMS})
		ctx.AddMarks("fire", 1)
	}
	stacks := c.crystal.Add(ctx.Now(), maxStacks, crystalDurationMS)
	ctx.Buff(combat.Buff{Key: "yanjingjia.crystal", Name: "蓄能结晶", Target: "team",
		Overlimit: stacks * overlimitPerStackPercent / 100, DurationMS: crystalDurationMS})
}
