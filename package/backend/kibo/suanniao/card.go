package suanniao

import (
	"math/rand"

	"maple/combat"
	"maple/kibo/factor"
)

type card struct {
	tier       int
	random     *rand.Rand
	nextPoison int
}

func newCard(level int) combat.Attachment {
	return &card{tier: level - 1}
}

func (c *card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if !factor.OwnDamage(ctx, sig) || sig.Periodic {
		return
	}
	if sig.Element == "wood" && ctx.Now() >= c.nextPoison {
		if c.random == nil {
			c.random = combat.NewRand("suanniao", ctx.Slot())
		}
		if c.random.Float64() < poisonChancePercent/100.0 {
			c.nextPoison = ctx.Now() + poisonCooldownMS
			ctx.ApplyPeriodic(combat.PeriodicDamage{
				Key: "suanniao.poison", Name: "植物毒素·中毒", Status: combat.DOTTarget,
				Hit:        combat.Hit{Kibo: true, Element: "none", Ratio: poisonDamagePerTickPercent / 100.0, DefensePenetration: poisonDefensePenetrationPercent / 100.0},
				DurationMS: poisonDurationMS, IntervalMS: poisonTickMS, MaxStacks: poisonMaxStacks,
			})
		}
	}

	// 木桩模型把三次砸地合并到收招，后两段可享受第一段留下的烟雾。
	if sig.Action != combat.Kibo || sig.KiboContact != 1 {
		return
	}
	// 500897006 的公式 2060 对每个接触者均读取施放者的基础破韧值。
	bonus := combat.ScalePercent(breakEfficiencyPercent, extraBreakPer100BreakPowerPercent[c.tier], extraBreakCapPercent[c.tier], ctx.KiboBaseStats().BreakPower/100)
	for delay := 0; delay < smokeDurationMS; delay += smokeRepeatMS {
		ctx.After(delay, func(ctx combat.Context) {
			// 500897001–4 分敌我阵营检测。只让本次接触时在场的角色和搭档获得增益。
			ctx.Buff(combat.Buff{Key: "suanniao.smoke", Name: "充分入味", Target: "enemy", Unique: true, MaxStacks: 1,
				Vulnerability: vulnerabilityPercent / 100.0, DurationMS: smokeEffectMS})
			ctx.Buff(combat.Buff{Key: "suanniao.break", Name: "充分入味", Target: "team", Unique: true, MaxStacks: 1,
				TargetSlot: ctx.ActiveMember().Slot(), BreakEfficiency: bonus, DurationMS: smokeEffectMS})
		})
	}
}
