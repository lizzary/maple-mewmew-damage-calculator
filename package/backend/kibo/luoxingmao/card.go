package luoxingmao

import (
	"maple/combat"
	"maple/kibo/public"
)

type card struct{ stars public.Starlight }

func newCard(int) combat.Attachment { return &card{} }

func (c *card) OnEvent(ctx combat.Context, sig combat.Signal) {
	switch sig.Kind {
	case "battleStart":
		c.stars.Start(ctx.Now())
	case "kibo":
		if sig.Slot == ctx.Slot() {
			_, label := c.stars.Fire(ctx.Now())
			ctx.Log(label)
			// 光超限及其真实伤害均来自奇波，仅结算共享印记的消耗。
			ctx.ConsumeMarks("light", 1)
		}
	}
}
