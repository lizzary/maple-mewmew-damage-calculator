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
	return &card{attack: (baseAttackPercent + extraAttackCapPercent[level-1]) / 100, vulnerability: vulnerabilityPercent[level-1] / 100}
}

func (c *card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Kind != "kibo" || sig.Slot != ctx.Slot() {
		return
	}
	if ctx.Now() >= c.expires {
		c.stacks = 0
	}
	// Count 只统计漩涡接触，不包含前置飞弹和终结爆炸；未知命中数按一次。
	c.stacks = min(maxNebulaStacks, c.stacks+max(1, sig.Count))
	c.expires = ctx.Now() + nebulaDurationMS
	ctx.Buff(combat.Buff{Key: "xingyunyio.nebula", Name: "黑暗星云", Target: "enemy", Element: "dark", Vulnerability: float64(c.stacks) * c.vulnerability, DurationMS: nebulaDurationMS})
	ctx.Buff(combat.Buff{Key: "xingyunyio.attack", Name: "星云连射", Target: "team", OwnerElement: "dark", Attack: c.attack, DurationMS: 16000})
	ctx.Buff(combat.Buff{Key: "xingyunyio.dark", Name: "幽暗氛围", Target: "self", Element: "dark", Damage: partnerDarkDamagePercent / 100.0, DurationMS: 15000})
	// 每次模拟使用同一随机序列；按槽位区分不同伊欧。木桩不行动，奇波不结算异常伤害。
	if c.random == nil {
		c.random = rand.New(rand.NewSource(int64(500220 + ctx.Slot())))
	}
	if c.random.Intn(100/chaosChancePercent) == 0 {
		// 只登记状态。特技未另列时长，取通用中毒、裂伤、冰冻和麻痹窗口。
		conditions := [...]struct {
			key, name string
			status    combat.TargetCondition
			duration  int
		}{
			{"poison", "中毒", combat.DOTTarget, 30_000},
			{"wound", "裂伤", combat.WoundTarget, 30_000},
			{"freeze", "冰冻", combat.FrozenTarget, 4_000},
			{"paralysis", "麻痹", combat.ParalyzedTarget, 9_500},
		}
		condition := conditions[c.random.Intn(len(conditions))]
		ctx.Log("混沌星云·" + condition.name)
		ctx.Buff(combat.Buff{Key: "xingyunyio." + condition.key, Name: condition.name, Target: "enemy", Status: condition.status, DurationMS: condition.duration})
	}
}
