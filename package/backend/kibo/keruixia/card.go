package keruixia

import "maple/combat"

type card struct {
	tier  int
	field int
	entry int
}

func newCard(skillLevel int) combat.Attachment {
	return &card{tier: skillLevel - 1}
}

func (c *card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Kind == "switch" && sig.Slot != ctx.Slot() {
		c.entry++
		ctx.RemoveBuff("keruixia.growth")
		return
	}
	if sig.Slot != ctx.Slot() {
		return
	}
	if sig.Kind == "battleStart" || sig.Kind == "enterField" {
		c.entry++
		c.grow(ctx, c.entry, 1)
		return
	}
	if sig.Kind != "kibo" {
		return
	}
	hp := ctx.KiboBaseStats().HP
	ctx.Buff(combat.Buff{Key: "keruixia.field", Name: "丰收领域", Target: "team", DurationMS: ticks * tickMS,
		Attack:  combat.ScalePercent(baseAttackPercent, attackPer1000HP[c.tier], extraAttackCap[c.tier], hp/1000),
		Defense: combat.ScalePercent(baseDefensePercent, defensePer1000HP[c.tier], extraDefenseCap[c.tier], hp/1000)})
	amount := hp * healPercent[c.tier] / 100
	c.field++
	current := c.field
	for tick := 1; tick <= ticks; tick++ {
		ctx.After(tick*tickMS, func(ctx combat.Context) {
			if c.field == current {
				ctx.Heal(combat.Heal{Name: "丰收领域", Action: combat.Kibo, Amount: amount})
			}
		})
	}
	// 黄金永恒需要搭档被击败。
}

func (c *card) grow(ctx combat.Context, entry, tick int) {
	ctx.After(growthTickMS, func(ctx combat.Context) {
		if entry != c.entry || !ctx.Active() {
			return
		}
		bonus := min(growthCapPercent, float64(tick)*growthPerTickPercent) / 100
		ctx.Buff(combat.Buff{Key: "keruixia.growth", Name: "光合叶片", Target: "self", KiboOnly: true, Attack: bonus, Defense: bonus})
		if tick < growthCapPercent/growthPerTickPercent {
			c.grow(ctx, entry, tick+1)
		}
	})
}
