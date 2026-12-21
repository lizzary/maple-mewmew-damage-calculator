package luoyilai

import (
	"maple/combat"
	"maple/kibo/factor"
)

type card struct{}

func newCard(int) combat.Attachment { return &card{} }

func (c *card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Action != combat.Kibo || sig.KiboContact == 0 || !factor.OwnDamage(ctx, sig) {
		return
	}
	ctx.Buff(combat.Buff{Key: "luoyilai.judgment", Name: "神圣惩戒", Target: "enemy", Element: "light",
		Unique: true, MaxStacks: maxStacks, Vulnerability: vulnerabilityPerHitPercent / 100.0, DurationMS: durationMS})
}
