package jiaoxiarufeng

import (
	"math/rand"

	"maple/combat"
	"maple/kibo/factor"
)

type card struct{ random *rand.Rand }

func newCard() combat.Attachment { return &card{} }

func (c *card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if !factor.OwnDamage(ctx, sig) {
		return
	}
	if c.random == nil {
		c.random = rand.New(rand.NewSource(int64(skillID + ctx.Slot())))
	}
	if c.random.Intn(100) < chancePercent {
		ctx.Buff(combat.Buff{Key: key, Name: name, Target: "enemy", DefenseReduction: defenseReductionPercent / 100.0, DurationMS: durationMS})
	}
}
