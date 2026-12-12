package xingyun

import (
	"math/rand"

	"maple/combat"
)

type card struct{ random *rand.Rand }

func newCard() combat.Attachment { return &card{} }

func (c *card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Slot != ctx.Slot() || (sig.Kind != "kibo" && sig.Kind != combat.KiboSkill) {
		return
	}
	if c.random == nil {
		c.random = rand.New(rand.NewSource(int64(skillID + ctx.Slot())))
	}
	if c.random.Intn(100) < chancePercent {
		ctx.Buff(combat.Buff{Key: key, Name: name, Target: "self", KiboOnly: true, Overlimit: overlimitPercent / 100.0, CritDamage: critDamagePercent / 100.0, DurationMS: durationMS})
	}
}
