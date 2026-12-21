package feixinque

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
		// 搭档立即拾取。医疗包在拾取首帧治疗，之后每秒一次，不随换人转移。
		c.cast++
		cast := c.cast
		for tick := range ticks {
			ctx.After(tick*tickMS, func(ctx combat.Context) {
				if c.cast == cast {
					ctx.Heal(combat.Heal{Name: "医疗快递", Action: combat.Kibo, Amount: ctx.KiboStats().HP * healPerTickMaxHPPercent[c.tier] / 100, TargetSlot: ctx.Slot()})
				}
			})
		}
	}
}
