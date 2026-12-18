package starlitmemory

import (
	"maple/combat"
	"maple/spirits/public"
)

type card struct{ grade int }

func (c *card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Kind == "equip" {
		public.WatchThunderMarks(ctx, c.refresh)
	}
}

func (c *card) refresh(ctx combat.Context, duration int) {
	for _, action := range []combat.Action{combat.E, combat.Q} {
		ctx.Buff(combat.Buff{
			Key: "starlitmemory." + string(action), Name: "星晚的追忆", Target: "self",
			Action: action, DurationMS: duration, Damage: skillDamagePercent[c.grade] / 100,
		})
	}
}
