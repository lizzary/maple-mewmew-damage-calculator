package xiaomianfu

import "maple/combat"

type card struct{ attack float64 }

func newCard(level int) combat.Attachment {
	return card{attack: (baseAttackPercent + extraAttackCapPercent[level-1]) / 100}
}

func (c card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Kind != "kibo" || sig.Slot != ctx.Slot() {
		return
	}
	ctx.Buff(combat.Buff{Key: "xiaomianfu.attack", Name: "汹涌音波", Target: "team", OwnerElement: "dark",
		Attack: c.attack, DurationMS: durationMS})
	ctx.AddMarks("dark", darkMarks)
	// 强酸体液的诅咒依赖奇波自身造成伤害。
}
