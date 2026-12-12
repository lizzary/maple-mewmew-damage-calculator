package keruixia

import (
	"maple/combat"
	"maple/kibo/public"
)

type card struct {
	attack, defense float64
	field           int
	growth          public.Photosynthesis
}

func newCard(skillLevel int) combat.Attachment {
	return &card{attack: (baseAttackPercent + extraAttackCap[skillLevel-1]) / 100, defense: (baseDefensePercent + extraDefenseCap[skillLevel-1]) / 100}
}
func (c *card) OnEvent(ctx combat.Context, sig combat.Signal) {
	c.growth.OnEvent(ctx, sig, "keruixia.growth")
	if sig.Kind != "kibo" || sig.Slot != ctx.Slot() {
		return
	}
	ctx.Buff(combat.Buff{Key: "keruixia.field", Name: "丰收领域", Target: "team", Attack: c.attack, Defense: c.defense, DurationMS: ticks * tickMS})
	// 重放特技时从新领域开始计时。奇波没有生命面板，保留治疗事件和缺失量。
	c.field++
	current := c.field
	for tick := 1; tick <= ticks; tick++ {
		ctx.After(tick*tickMS, func(ctx combat.Context) {
			if c.field == current {
				ctx.Heal(combat.Heal{Name: "丰收领域", Action: combat.Kibo, Amount: combat.Missing})
			}
		})
	}
	// 黄金永恒需要搭档被击败。
}
