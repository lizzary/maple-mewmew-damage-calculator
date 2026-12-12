package sirong

import (
	"maple/combat"
	"maple/kibo/factor"
	"maple/kibo/public"
)

type card struct {
	stacks  int
	casting bool
}

func newCard(int) combat.Attachment { return &card{} }

func (c *card) OnEvent(ctx combat.Context, sig combat.Signal) {
	public.Pattern(ctx, sig)
	if sig.Slot != ctx.Slot() {
		return
	}
	const key = "sirong.beam"
	switch sig.Kind {
	case "equip":
		public.WarmFur(ctx, "sirong.fur")
	case "kibo":
		c.casting = true
	case "hit":
		if c.casting && sig.Action == combat.Kibo && factor.OwnDamage(ctx, sig) && c.stacks < maxAttackStacks {
			c.stacks++
			ctx.Buff(combat.Buff{Key: key, Name: "绒心光线", Target: "self", KiboOnly: true, Attack: float64(c.stacks) * attackPerHitPercent / 100})
		}
	case combat.KiboEnd:
		c.casting = false
		if c.stacks > 0 {
			ctx.RemoveBuff(key)
			c.stacks = 0
		}
	}
}
