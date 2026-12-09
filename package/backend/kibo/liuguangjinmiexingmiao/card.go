package liuguangjinmiexingmiao

import (
	"maple/combat"
	"maple/kibo/public"
)

type card struct {
	stars           public.Starlight
	stacks, expires int
}

func newCard(int) combat.Attachment { return &card{} }

func (c *card) OnEvent(ctx combat.Context, sig combat.Signal) {
	switch sig.Kind {
	case "battleStart":
		c.stars.Start(ctx.Now())
	case "kibo":
		if sig.Slot != ctx.Slot() {
			return
		}
		bolts, label := c.stars.Fire(ctx.Now())
		ctx.Log(label)
		if ctx.Now() >= c.expires {
			c.stacks = 0
		}
		// 星光弹瞬发全中木桩。最后一枚璀璨光弹不叠烬灭。
		c.stacks = min(maxStacks, c.stacks+bolts)
		c.expires = ctx.Now() + durationMS
		ctx.Buff(combat.Buff{Key: "liuguangjinmiexingmiao.embers", Name: "烬灭", Target: "enemy", DefenseReduction: float64(c.stacks) * defenseReductionPercent / 100, DurationMS: durationMS})
	}
}
