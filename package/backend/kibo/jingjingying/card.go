package jingjingying

import "maple/combat"

type card struct{ dance int }

func newCard(int) combat.Attachment { return &card{} }

func (c *card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Kind != "kibo" || sig.Slot != ctx.Slot() {
		return
	}
	ctx.Buff(combat.Buff{Key: "jingjingying.shield", Name: "晶萤之舞·护盾", Target: "team", Shield: combat.Missing, DurationMS: 10000})
	ctx.AddMarks("light", 1)
	ctx.Heal(combat.Heal{Name: "治愈微光", Action: combat.Kibo, Amount: combat.Missing})

	c.dance++
	current := c.dance
	for tick := 1; tick <= 4; tick++ {
		ctx.After(tick*1000, func(ctx combat.Context) {
			if c.dance != current {
				return
			}
			ctx.Heal(combat.Heal{Name: "晶萤之舞", Action: combat.Kibo, Amount: combat.Missing})
			if tick == 4 {
				ctx.Heal(combat.Heal{Name: "晶萤之舞·结束", Action: combat.Kibo, Amount: combat.Missing})
			}
		})
	}
}
