package manyinhua

import "maple/combat"

type card struct {
	tier  int
	entry int
	cast  int
}

func newCard(level int) combat.Attachment { return &card{tier: level - 1} }

const growthKey = "manyinhua.growth"

func (c *card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Kind == "switch" && sig.Slot != ctx.Slot() {
		c.entry++
		ctx.RemoveBuff(growthKey)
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
	if sig.Kind == "kibo" {
		// 50004802 的每次友方接触把 500048003 和 500048019 发给当时在场的角色及奇波。
		// 保留起手授盾和首个完整间隔后开始治疗的时点。
		shield := func(ctx combat.Context, slot int, hp float64) {
			ctx.Buff(combat.Buff{Key: "manyinhua.shield", Name: "蔓音回响·护盾", Target: "team", TargetSlot: slot, Unique: true,
				Shield: hp * shieldMaxHPPercent[c.tier] / 100, DurationMS: shieldDurationMS})
		}
		shield(ctx, ctx.ActiveMember().Slot(), ctx.KiboStats().HP)
		c.cast++
		cast := c.cast
		for tick := 1; tick <= ticks; tick++ {
			ctx.After(tick*tickMS, func(ctx combat.Context) {
				if c.cast == cast {
					slot, hp := ctx.ActiveMember().Slot(), ctx.KiboStats().HP
					ctx.Heal(combat.Heal{Name: "蔓音回响", Action: combat.Kibo, TargetSlot: slot, IncludeKibo: true, Amount: hp * healPerTickMaxHPPercent[c.tier] / 100})
					shield(ctx, slot, hp)
				}
			})
		}
	}
}

func (c *card) grow(ctx combat.Context, entry, tick int) {
	ctx.After(growthTickMS, func(ctx combat.Context) {
		if entry != c.entry || !ctx.Active() {
			return
		}
		bonus := min(growthCapPercent, float64(tick)*growthPerTickPercent) / 100
		ctx.Buff(combat.Buff{Key: growthKey, Name: "光合叶片", Target: "self", KiboOnly: true, Attack: bonus, Defense: bonus})
		if tick < growthCapPercent/growthPerTickPercent {
			c.grow(ctx, entry, tick+1)
		}
	})
}
