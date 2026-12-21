package bustling

import "maple/combat"

type card struct {
	grade int
}

func (c *card) OnEvent(ctx combat.Context, sig combat.Signal) {
	// 19007920 挂载的九个触发器均有条件 14,0。参照失控飞行 19002201
	// 和星之意志 19010220 推定持有者须在场，印记来源可为后台队友。
	if sig.Kind != "markGain" || sig.Count <= 0 || !ctx.Active() {
		return
	}
	ctx.Buff(combat.Buff{Key: "bustling." + sig.Element, Name: "热火朝天·全队攻击", Target: "team", PartnerOnly: true, Unique: true, DurationMS: 24000, Attack: attackPercentPerElement[c.grade] / 100})
}
