package tuotuolong

import "maple/combat"

type card struct {
	tier int
}

func newCard(level int) combat.Attachment { return card{tier: level - 1} }

func (c card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Slot != ctx.Slot() {
		return
	}
	switch sig.Kind {
	case "equip":
		// 510131101 的队伍标签 1000 同时覆盖角色和奇波，伤害标签限光属性 38。
		ctx.Buff(combat.Buff{
			Key: "tuotuolong.refractiveSkin", Name: "折光表皮", Target: "team", Unique: true,
			Element: "light", RequireElementTag: true, Overlimit: lightOverlimitPercent / 100.0,
		})
	case "kibo":
		ctx.AddMarks("light", 1)
		ctx.Buff(combat.Buff{
			Key: "tuotuolong.attack", Name: "震地回响", Target: "team", Unique: true,
			Attack: combat.ScalePercent(baseAttackPercent, perUnit[c.tier], extraAttackCap[c.tier], ctx.KiboBaseStats().HP/1000), DurationMS: durationMS,
		})
	}
}
