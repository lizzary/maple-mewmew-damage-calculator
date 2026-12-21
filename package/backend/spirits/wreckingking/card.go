package wreckingking

import "maple/combat"

type card struct {
	grade int
}

func (c *card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Kind != combat.ToughnessBreak || sig.Slot != ctx.Slot() {
		return
	}
	// 19010601 监听携带者。只有合击槽 208 通过 19010605 另挂自带奇波监听 19010603。
	if sig.Kibo && sig.Action != combat.JointStrike {
		return
	}
	ctx.Buff(combat.Buff{Key: "wreckingking.attack", Name: "破坏大王·全队攻击", Target: "team", PartnerOnly: true, Unique: true, Attack: teamAttackPercent[c.grade] / 100, DurationMS: 24000})
}
