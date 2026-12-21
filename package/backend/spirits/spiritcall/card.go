package spiritcall

import (
	"fmt"
	"maple/combat"
)

type card struct {
	grade int
}

func (c *card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Slot != ctx.Slot() || sig.Kind != "action" || sig.Action != combat.Exit {
		return
	}
	// 木桩不攻击，沿用治疗角色的口径记录每位队员的名义恢复量。
	ctx.Log(fmt.Sprintf("唤灵·全队治疗 %.2f", ctx.MaxHP()*maxHPHealPercent[c.grade]/100))
	ctx.Heal(combat.Heal{Name: "唤灵", Amount: ctx.MaxHP() * maxHPHealPercent[c.grade] / 100})
	ctx.Buff(combat.Buff{
		Key: "spiritcall.attack", Name: "唤灵·全队攻击", Target: "team", PartnerOnly: true, Unique: true,
		Attack: teamAttackPercent[c.grade] / 100, DurationMS: 24000,
	})
}
