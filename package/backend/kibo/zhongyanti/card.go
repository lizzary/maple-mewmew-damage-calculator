package zhongyanti

import "maple/combat"

type card struct{ hoof combat.CritStacks }

func newCard(int) combat.Attachment { return &card{} }

func (c *card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Slot != ctx.Slot() || sig.Kind != "hit" || !sig.Kibo {
		return
	}
	if sig.Action == combat.Kibo && sig.KiboContact == 1 && sig.Damage > 0 {
		ctx.Buff(combat.Buff{Key: "zhongyanti.earth", Name: "震袭连踏", Target: "enemy", Unique: true, Element: "earth",
			BreakTaken: earthBreakTakenPercent / 100.0, DurationMS: durationMS})
	}
	if sig.CritChance <= 0 {
		return
	}
	c.hoof.Add(ctx, sig.CritChance, 1, traitDurationMS, func(ctx combat.Context, chance float64) {
		const key = "zhongyanti.hoof"
		if chance == 0 {
			ctx.RemoveBuff(key)
			return
		}
		ctx.Buff(combat.Buff{Key: key, Name: "铁蹄", Target: "self", KiboOnly: true,
			BreakEfficiency: chance * kiboBreakEfficiencyPercent / 100})
	})
}
