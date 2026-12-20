package lingqiaoconghui

import (
	"maple/combat"
	"maple/kibo/factor"
)

type card struct{}

func newCard() combat.Attachment { return &card{} }

func (c *card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if factor.OwnDamage(ctx, sig) {
		ctx.Buff(combat.Buff{
			Key: key, Name: name, Target: "enemy", Unique: true, DurationMS: durationMS,
			ElementalVulnerability: elementalVulnerabilityPercent / 100.0,
		})
	}
}
