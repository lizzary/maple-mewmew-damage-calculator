package helidashi

import "maple/combat"

type card struct{ stacks int }

func newCard(int) combat.Attachment { return &card{} }

func (c *card) OnEvent(ctx combat.Context, sig combat.Signal) {
	switch sig.Kind {
	case "markGain":
		if sig.Element != "water" {
			return
		}
		const key = "helidashi.talent"
		if !ctx.HasBuff(key) {
			c.stacks = 0
		}
		c.stacks = min(maxStacks, c.stacks+sig.Count)
		ctx.Buff(combat.Buff{Key: key, Name: "驭水天赋", Target: "self", KiboOnly: true,
			Attack:          float64(c.stacks) * kiboAttackPerStackPercent / 100,
			BreakEfficiency: float64(c.stacks) * kiboBreakPerStackPercent / 100, DurationMS: durationMS})
	case "kibo":
		if sig.Slot == ctx.Slot() {
			ctx.Buff(combat.Buff{Key: "helidashi.break", Name: "大师狸击", Target: "self", KiboOnly: true,
				BreakEfficiency: breakEfficiencyPercent / 100.0, DurationMS: durationMS})
		}
	}
}
