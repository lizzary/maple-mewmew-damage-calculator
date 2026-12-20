package huangyuaerbi

import "maple/combat"

type card struct{}

func newCard(int) combat.Attachment { return card{} }

func (card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Slot != ctx.Slot() {
		return
	}
	switch sig.Kind {
	case "equip":
		// 超级智慧只给特技加攻击，按触发期望与其他攻击百分比相加。
		ctx.Buff(combat.Buff{Key: "huangyuaerbi.wisdom", Name: "聪慧眼神", Target: "self", KiboOnly: true,
			Action: combat.Kibo, Attack: wisdomChancePercent * wisdomSkillAttackPercent / 10000.0})
	case "kibo":
		combat.BuffPair(ctx, combat.Buff{Key: "huangyuaerbi.light", Name: "灵光狂闪",
			Element: "light", Damage: lightDamagePercent / 100.0, DurationMS: durationMS})
		combat.BuffPair(ctx, combat.Buff{Key: "huangyuaerbi.crit", Name: "灵光狂闪",
			CritDamage: critDamagePercent / 100.0, DurationMS: durationMS})
	}
}
