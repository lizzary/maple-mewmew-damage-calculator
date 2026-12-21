package fuyun

import "maple/combat"

type card struct{ cast, tier int }

func newCard(level int) combat.Attachment { return &card{tier: level - 1} }

func (c *card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Slot != ctx.Slot() {
		return
	}
	switch sig.Kind {
	case "equip":
		ctx.Buff(combat.Buff{Key: "kibo.warmth", Name: "暖绒绒", Target: "team", Unique: true, HealingReceived: warmthPercent / 100.0})
	case "kibo":
		ctx.AddMarks("water", waterMarks)
		c.cast++
		cast := c.cast
		for tick := 1; tick <= ticks; tick++ {
			ctx.After(tick*tickMS, func(ctx combat.Context) {
				if c.cast == cast {
					// 500399001 每次接触时治疗在场角色及其奇波，治疗量仍取浮云。
					ctx.Heal(combat.Heal{Name: "绽源之云", Action: combat.Kibo, TargetSlot: ctx.ActiveMember().Slot(),
						IncludeKibo: true, Amount: ctx.KiboStats().HP * healPerTickMaxHPPercent[c.tier] / 100})
				}
			})
		}
	}
}
