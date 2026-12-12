package yuguimian

import "maple/combat"

type card struct {
	marks           int
	stacks, expires int
}

func newCard(int) combat.Attachment { return &card{} }

func (c *card) OnEvent(ctx combat.Context, sig combat.Signal) {
	switch sig.Kind {
	case "markGain", "markConsume":
		// 印记全队共享，只有增幅封顶，实际持有数仍可超过十枚。
		if sig.Kind == "markGain" {
			c.marks += sig.Count
		} else {
			c.marks -= sig.Count
		}
		const key = "yuguimian.sword"
		if c.marks == 0 {
			ctx.RemoveBuff(key)
			return
		}
		ctx.Buff(combat.Buff{Key: key, Name: "幽剑", Target: "self", KiboOnly: true,
			CritDamage: float64(min(c.marks, maxMarks)) * kiboCritDamagePerMarkPercent / 100})
	case "kibo":
		if sig.Slot != ctx.Slot() {
			return
		}
		ctx.Buff(combat.Buff{Key: "yuguimian.break", Name: "狱火一闪", Target: "enemy", Element: "dark",
			BreakTaken: darkBreakTakenPercent / 100.0, DurationMS: durationMS})
		// 单木桩按斩击、爆发共十段全中，只结算附带效果。
		c.erode(ctx, skillHits)
	case "hit":
		if sig.Slot == ctx.Slot() && sig.Kibo && sig.Damage > 0 {
			c.erode(ctx, 1)
		}
	}
}

func (c *card) erode(ctx combat.Context, hits int) {
	if ctx.Now() >= c.expires {
		c.stacks = 0
	}
	c.stacks = min(erosionMaxStacks, c.stacks+hits)
	c.expires = ctx.Now() + erosionDurationMS
	ctx.Buff(combat.Buff{Key: "yuguimian.attack", Name: "暗焰侵蚀", Target: "self", KiboOnly: true,
		Attack: float64(c.stacks) * kiboAttackPerStackPercent / 100, DurationMS: erosionDurationMS})
	for _, element := range []string{"dark", "fire"} {
		ctx.Buff(combat.Buff{Key: "yuguimian." + element, Name: "暗焰侵蚀", Target: "enemy", Element: element,
			Vulnerability: float64(c.stacks) * vulnerabilityPerStackPercent / 100, DurationMS: erosionDurationMS})
	}
}
