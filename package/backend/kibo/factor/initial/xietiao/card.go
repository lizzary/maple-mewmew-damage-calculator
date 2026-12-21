package xietiao

import "maple/combat"

type card struct{}

func newCard() combat.Attachment { return &card{} }

func (c *card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Kind == "kibo" && sig.Slot == ctx.Slot() {
		// 532076002 在接收者身上合并，所有来源共用三层上限和到期时间。
		stacks := min(ctx.BuffStacks(key)+1, maxStacks)
		ctx.Buff(combat.Buff{Key: key, Name: name, Target: "team", Unique: true, Stacks: stacks,
			Overlimit: float64(stacks) * overlimitPercent / 100, DurationMS: durationMS})
	}
}
