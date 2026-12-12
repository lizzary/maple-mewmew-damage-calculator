package nightmemory

import "maple/combat"

type card struct {
	grade int
}

func (c *card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if (sig.Kind != "markGain" && sig.Kind != "markConsume") || (sig.Element != "water" && sig.Element != "light") {
		return
	}
	// 印记全队共享，队友产生和消耗印记也会改变携带者重击的结算。
	const key = "nightmemory.heavy"
	active := ctx.Marks("water") >= 2 || ctx.Marks("light") >= 2
	if active == ctx.HasBuff(key) {
		return
	}
	if !active {
		ctx.RemoveBuff(key)
		return
	}
	ctx.Buff(combat.Buff{
		Key: key, Name: "羽夜的思念·重击", Target: "self",
		Action: combat.Heavy, CritRate: heavyCritPercent[c.grade] / 100, Damage: heavyDamagePercent[c.grade] / 100,
	})
}
