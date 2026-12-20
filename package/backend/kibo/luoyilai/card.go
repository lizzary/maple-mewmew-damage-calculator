package luoyilai

import (
	"maple/combat"
	"maple/kibo/factor"
)

type card struct{ judgment factor.Stacks }

func newCard(int) combat.Attachment { return &card{} }

func (c *card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Action != combat.Kibo || sig.KiboContact == 0 || !factor.OwnDamage(ctx, sig) {
		return
	}
	stacks := c.judgment.Add(ctx.Now(), maxStacks, durationMS)
	ctx.Buff(combat.Buff{Key: "luoyilai.judgment", Name: "神圣惩戒", Target: "enemy", Element: "light",
		Vulnerability: stacks * vulnerabilityPerHitPercent / 100, DurationMS: durationMS})
}
