package starlitmemory

import "maple/combat"

type card struct{ active bool }

func newCard(combat.GearBuild) (combat.Attachment, error) { return &card{}, nil }

func (c *card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if (sig.Kind != "markGain" && sig.Kind != "markConsume") || sig.Element != "thunder" {
		return
	}
	active := ctx.Marks("thunder") >= 2
	if c.active == active {
		return
	}
	c.active = active
	for _, action := range []combat.Action{combat.E, combat.Q} {
		key := "starlitmemory." + string(action)
		if active {
			ctx.Buff(combat.Buff{Key: key, Name: "星晚的追忆", Target: "self", Action: action, Damage: skillDamagePercent / 100.0})
		} else {
			ctx.RemoveBuff(key)
		}
	}
}
