package yuguimian

import (
	"maple/combat"
	"maple/kibo/factor"
)

type card struct{ marks int }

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
	case "hit":
		if !factor.OwnDamage(ctx, sig) {
			return
		}
		if sig.Action == combat.Kibo && sig.KiboContact == 1 {
			ctx.Buff(combat.Buff{Key: "yuguimian.break", Name: "狱火一闪", Target: "enemy", Unique: true, Element: "dark",
				BreakTaken: darkBreakTakenPercent / 100.0, DurationMS: durationMS})
		}
		erode(ctx)
	}
}

func erode(ctx combat.Context) {
	// 510160902 仅在自身叠层，510160903 和 510160904 在受击目标上跨来源叠层。
	ctx.Buff(combat.Buff{Key: "yuguimian.attack", Name: "暗焰侵蚀", Target: "self", KiboOnly: true,
		MaxStacks: erosionMaxStacks, Attack: kiboAttackPerStackPercent / 100.0, DurationMS: erosionDurationMS})
	for _, element := range []string{"dark", "fire"} {
		ctx.Buff(combat.Buff{Key: "yuguimian." + element, Name: "暗焰侵蚀", Target: "enemy", Element: element, Unique: true,
			MaxStacks: erosionMaxStacks, Vulnerability: vulnerabilityPerStackPercent / 100.0, DurationMS: erosionDurationMS})
	}
}
