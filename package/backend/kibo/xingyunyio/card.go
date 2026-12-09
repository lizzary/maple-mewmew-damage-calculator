package xingyunyio

import (
	"math/rand"

	"maple/combat"
)

type card struct {
	attack, vulnerability float64
	stacks, expires       int
	random                *rand.Rand
}

func newCard(level int) combat.Attachment {
	return &card{attack: (1.5 + extraAttackCapPercent[level-1]) / 100, vulnerability: vulnerabilityPercent[level-1] / 100}
}

func (c *card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Kind != "kibo" || sig.Slot != ctx.Slot() {
		return
	}
	if ctx.Now() >= c.expires {
		c.stacks = 0
	}
	c.stacks = min(10, c.stacks+1)
	c.expires = ctx.Now() + 12000
	ctx.Buff(combat.Buff{Key: "xingyunyio.nebula", Name: "黑暗星云", Target: "enemy", Element: "dark", Vulnerability: float64(c.stacks) * c.vulnerability, DurationMS: 12000})
	ctx.Buff(combat.Buff{Key: "xingyunyio.attack", Name: "星云连射", Target: "team", OwnerElement: "dark", Attack: c.attack, DurationMS: 16000})
	ctx.Buff(combat.Buff{Key: "xingyunyio.dark", Name: "幽暗氛围", Target: "self", Element: "dark", Damage: .14, DurationMS: 15000})
	// 每次模拟使用同一随机序列；按槽位区分不同伊欧。木桩不行动，奇波不结算异常伤害。
	if c.random == nil {
		c.random = rand.New(rand.NewSource(int64(500220 + ctx.Slot())))
	}
	if c.random.Intn(5) == 0 {
		conditions := [...]string{"中毒", "裂伤", "冰冻", "麻痹"}
		ctx.Log("混沌星云·" + conditions[c.random.Intn(len(conditions))])
	}
}
