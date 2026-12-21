package jingjingying

import "maple/combat"

type card struct{ dance, tier int }

func newCard(level int) combat.Attachment { return &card{tier: level - 1} }

func (c *card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Kind != "kibo" || sig.Slot != ctx.Slot() {
		return
	}
	ctx.Buff(combat.Buff{Key: "jingjingying.shield", Name: "晶萤之舞·护盾", Target: "team", Unique: true, Shield: ctx.KiboStats().HP * shieldKiboMaxHPPercent / 100, DurationMS: shieldDurationMS})
	ctx.AddMarks("light", lightMarks)
	ctx.Heal(combat.Heal{Name: "治愈微光", Kibo: true, IncludeKibo: true, Amount: ctx.KiboStats().Attack * traitHealKiboAttackPercent / 100})

	c.dance++
	current := c.dance
	for tick := 1; tick <= ticks; tick++ {
		ctx.After(tick*tickMS, func(ctx combat.Context) {
			if c.dance != current {
				return
			}
			ctx.Heal(combat.Heal{Name: "晶萤之舞", Action: combat.Kibo, IncludeKibo: true, Amount: ctx.KiboStats().HP * healKiboMaxHPPercentPerTick[c.tier] / 100})
			if tick == ticks {
				ctx.Heal(combat.Heal{Name: "晶萤之舞·结束", Action: combat.Kibo, IncludeKibo: true, Amount: ctx.KiboStats().HP * finalHealKiboMaxHPPercent[c.tier] / 100})
			}
		})
	}
}
