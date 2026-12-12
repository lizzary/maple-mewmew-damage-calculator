package kukuerke

import (
	"maple/combat"
	"maple/kibo/factor"
	"maple/kibo/public"
)

type card struct {
	tail  public.HitDOT
	dance factor.Stacks
}

func newCard(int) combat.Attachment {
	return &card{tail: public.HitDOT{Key: "kukuerke.tail", Name: "钢尾·裂伤", OnCrit: true, Status: combat.WoundTarget, Seed: 500306, DurationMS: woundSeconds * 1000}}
}

func (c *card) OnEvent(ctx combat.Context, sig combat.Signal) {
	public.Pattern(ctx, sig)
	c.tail.OnEvent(ctx, sig)
	if factor.OwnDamage(ctx, sig) && sig.Action == combat.Kibo {
		const duration = windDanceSeconds * 1000
		n := c.dance.Add(ctx.Now(), windDanceMaxStacks, duration)
		ctx.Buff(combat.Buff{Key: "kukuerke.dance", Name: "风舞", Target: "self", KiboOnly: true, Attack: n * windDancePercent / 100, DurationMS: duration})
	}
}
