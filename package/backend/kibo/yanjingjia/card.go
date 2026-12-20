package yanjingjia

import (
	"maple/combat"
	"maple/kibo/factor"
)

type card struct {
	tier    int
	crystal factor.Stacks
}

func newCard(level int) combat.Attachment {
	return &card{tier: level - 1}
}

func (c *card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Slot != ctx.Slot() || (sig.Kind != "kibo" && sig.Kind != combat.KiboSkill) {
		return
	}
	if sig.Kind == "kibo" {
		overlimit := combat.ScalePercent(baseOverlimitPercent, extraOverlimitPer1000HPPercent[c.tier], extraOverlimitCapPercent[c.tier], ctx.KiboBaseStats().HP/1000)
		ctx.Buff(combat.Buff{Key: "yanjingjia.overlimit", Name: "炎晶爆袭", Target: "team", OwnerElement: "fire",
			Overlimit: overlimit, DurationMS: durationMS})
		ctx.AddMarks("fire", 1)
	}
	stacks := c.crystal.Add(ctx.Now(), maxStacks, crystalDurationMS)
	ctx.Buff(combat.Buff{Key: "yanjingjia.crystal", Name: "蓄能结晶", Target: "team",
		Overlimit: stacks * overlimitPerStackPercent / 100, DurationMS: crystalDurationMS})
}
