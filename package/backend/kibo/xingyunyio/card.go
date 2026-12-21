package xingyunyio

import (
	"math/rand"

	"maple/combat"
)

type card struct {
	tier   int
	random *rand.Rand
}

func newCard(level int) combat.Attachment {
	return &card{tier: level - 1}
}

func (c *card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Slot != ctx.Slot() {
		return
	}
	if sig.Kind == "hit" && sig.Kibo && sig.Name == vortexName && sig.Damage > 0 {
		ctx.Buff(combat.Buff{Key: "xingyunyio.nebula", Name: "黑暗星云", Target: "enemy", Element: "dark",
			Unique: true, MaxStacks: maxNebulaStacks, Vulnerability: vulnerabilityPercent[c.tier] / 100, DurationMS: nebulaDurationMS})
	}
	if sig.Kind != "kibo" {
		return
	}
	attack := combat.ScalePercent(baseAttackPercent, perUnit[c.tier], extraAttackCapPercent[c.tier], ctx.KiboBaseStats().Attack/100)
	ctx.Buff(combat.Buff{Key: "xingyunyio.attack", Name: "星云连射", Target: "team", Unique: true, OwnerElement: "dark", Attack: attack, DurationMS: buffDurationMS})
	combat.BuffPair(ctx, combat.Buff{Key: "xingyunyio.dark", Name: "幽暗氛围", Element: "dark", Damage: partnerDarkDamagePercent / 100.0, DurationMS: auraDurationMS})
	// 每次模拟使用同一随机序列；按槽位区分不同伊欧。木桩不行动，奇波不结算异常伤害。
	if c.random == nil {
		c.random = combat.NewRand("xingyunyio", ctx.Slot())
	}
	if c.random.Intn(100/chaosChancePercent) == 0 {
		// 只登记状态。600075 与电灵偶共享同一麻痹状态。
		condition := conditions[c.random.Intn(len(conditions))]
		ctx.Log("混沌星云·" + condition.name)
		ctx.Buff(combat.Buff{Key: condition.key, Name: condition.name, Target: "enemy", Unique: true, Status: condition.status, DurationMS: condition.duration})
	}
}
