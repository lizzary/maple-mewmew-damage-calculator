package yanjingjia

import "maple/combat"

type card struct{ tier int }

func newCard(level int) combat.Attachment {
	return &card{tier: level - 1}
}

func (c *card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Slot != ctx.Slot() || (sig.Kind != "kibo" && sig.Kind != combat.KiboSkill) {
		return
	}
	if sig.Kind == "kibo" {
		overlimit := combat.ScalePercent(baseOverlimitPercent, extraOverlimitPer1000HPPercent[c.tier], extraOverlimitCapPercent[c.tier], ctx.KiboBaseStats().HP/1000)
		ctx.Buff(combat.Buff{Key: "yanjingjia.overlimit", Name: "炎晶爆袭", Target: "team", Unique: true, OwnerElement: "fire",
			Overlimit: overlimit, DurationMS: durationMS})
		ctx.AddMarks("fire", 1)
	}
	// 510130402 与蓝晶刺共用层数，目标 15、16 分别指向全队角色和奇波。
	ctx.Buff(combat.Buff{Key: "kibo.crystal", Name: "蓄能结晶", Target: "team", Unique: true, MaxStacks: maxStacks,
		Overlimit: overlimitPerStackPercent / 100.0, DurationMS: crystalDurationMS})
}
