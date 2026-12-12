package rongrongyun

import (
	"maple/combat"
	"maple/kibo/public"
)

type card struct{ cast int }

func newCard(int) combat.Attachment { return &card{} }

func (c *card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Slot != ctx.Slot() {
		return
	}
	switch sig.Kind {
	case "equip":
		public.Warmth(ctx)
	case "kibo":
		c.cast++
		cast := c.cast
		// 三段碰撞位于第 40、130、220 帧。首跳随特技瞬发，后续保留相对间隔。
		pulse(ctx)
		for tick := 1; tick < ticks; tick++ {
			ctx.After(tick*tickMS, func(ctx combat.Context) {
				if c.cast == cast {
					pulse(ctx)
				}
			})
		}
	}
}

func pulse(ctx combat.Context) {
	ctx.Heal(combat.Heal{Name: "风绒守护", Action: combat.Kibo, Amount: combat.Missing})
	ctx.Buff(combat.Buff{Key: "rongrongyun.speed", Name: "风绒守护", Target: "team",
		MoveSpeed: moveSpeedPercent / 100.0, DurationMS: durationMS})
}
