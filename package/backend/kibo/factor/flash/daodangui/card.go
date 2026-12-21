package daodangui

import (
	"math/rand"

	"maple/combat"
)

type card struct{ random *rand.Rand }

func newCard() combat.Attachment { return &card{} }

func (c *card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Kind != "battleStart" {
		return
	}
	// Each source has its own repeatable sequence, including when off field.
	c.random = combat.NewRand(ID, ctx.Slot())
	ctx.After(intervalMS, c.tick)
}

func (c *card) tick(ctx combat.Context) {
	b := combat.Buff{Name: name, Target: "enemy", DurationMS: durationMS}
	// 533802003 按目标覆盖（3），533802004 和 533802002 每次独立生效（1）。
	switch c.random.Intn(3) {
	case 0:
		b.Unique = true
		b.Key, b.DefenseFlat = key+".defense", defenseFlat
	case 1:
		b.Coexist = true
		b.Key, b.AttackFlat = key+".attack", attackFlat
	case 2:
		b.Coexist = true
		b.Key, b.ElementalVulnerability = key+".resistance", elementalVulnerabilityPercent/100.0
	}
	ctx.Buff(b)
	ctx.After(intervalMS, c.tick)
}
