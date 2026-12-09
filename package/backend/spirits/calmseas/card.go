package calmseas

import "maple/combat"

type card struct{ attackUntil int }

func newCard(combat.GearBuild) (combat.Attachment, error) { return &card{}, nil }

func (c *card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Slot != ctx.Slot() {
		return
	}
	if sig.Kind == "action" && sig.Action == combat.E {
		c.attackUntil = ctx.Now() + 15000
		ctx.Buff(combat.Buff{Key: "calmseas.attack", Name: "今日风平浪静·攻击", Target: "team", Attack: attackPercent / 100.0, DurationMS: 15000})
	}
	if sig.Kind == "cast" && sig.Action == combat.Q && ctx.Now() < c.attackUntil {
		ctx.Buff(combat.Buff{Key: "calmseas.damage", Name: "今日风平浪静·伤害", Target: "team", Damage: damagePercent / 100.0, DurationMS: 15000})
	}
}
