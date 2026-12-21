package rongrongyun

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
		c.cast++
		cast := c.cast
		// 三段碰撞位于第 40、130、220 帧。首跳随特技瞬发，后续保留相对间隔。
		c.pulse(ctx)
		for tick := 1; tick < ticks; tick++ {
			ctx.After(tick*tickMS, func(ctx combat.Context) {
				if c.cast == cast {
					c.pulse(ctx)
				}
			})
		}
	}
}

func (c *card) pulse(ctx combat.Context) {
	// 500358001 与 500358004 共用环形碰撞区，逐跳取当前在场的角色和奇波。
	slot := ctx.ActiveMember().Slot()
	ctx.Heal(combat.Heal{Name: "风绒守护", Action: combat.Kibo, TargetSlot: slot, IncludeKibo: true, Amount: ctx.KiboStats().HP * healPerTickMaxHPPercent[c.tier] / 100})
	ctx.Buff(combat.Buff{Key: "rongrongyun.speed", Name: "风绒守护", Target: "team", TargetSlot: slot, Unique: true,
		MoveSpeed: moveSpeedPercent / 100.0, DurationMS: durationMS})
}
