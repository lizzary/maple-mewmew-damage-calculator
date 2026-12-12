package abi

import (
	"fmt"
	"maple/combat"
)

type card struct {
	tuning, nextRefund, nextEnergy int
	levels                         map[string]int
	stage, nextHeavy               int
}

func (c *card) ratio(table string, skill combat.Action) float64 {
	ratio := skills[table][max(1, c.levels[string(skill)])-1] / 100
	if skill == combat.Heavy && c.tuning >= 4 {
		ratio *= 1.10
	}
	return ratio
}

func (c *card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Slot != ctx.Slot() || sig.Kibo {
		return
	}
	if sig.Kind == "cast" && c.tuning >= 6 && (sig.Action == combat.Heavy || sig.Action == combat.Q) {
		ctx.Buff(combat.Buff{Key: "abi.appetite", Name: "阿比大胃王", Target: "team", HeavyDamage: .18, DurationMS: 24000})
	}
	if sig.Kind != "hit" {
		return
	}
	if c.tuning >= 2 && sig.Overlimit && ctx.Now() >= c.nextRefund {
		c.nextRefund = ctx.Now() + 15000
		if left := ctx.Cooldown("e"); left > 0 {
			combat.SetRemainingSkillCooldown(ctx, max(0, left-3000))
		}
		ctx.Buff(combat.Buff{Key: "abi.pounce", Name: "阿比扑过去", Target: "self", Damage: .12, DurationMS: 10000})
	}
	if c.tuning >= 4 && ctx.Now() >= c.nextEnergy {
		c.nextEnergy = ctx.Now() + 20000
		ctx.RestoreEnergy(15)
	}
}

func markType(ctx combat.Context, minimum int) string {
	for _, element := range []string{"water", "wood"} {
		if ctx.Marks(element) >= minimum {
			return element
		}
	}
	return ""
}

func consume(ctx combat.Context, minimum int) {
	if element := markType(ctx, minimum); element != "" {
		n := ctx.ConsumeMarks(element, 2)
		ctx.BurstOnce(element, n)
		ctx.Pursuit(n)
	}
}

func (c *card) Plan(ctx combat.Context, action combat.Action) (combat.Plan, error) {
	switch action {
	case combat.Light:
		stage := c.stage%4 + 1
		name := fmt.Sprintf("阿比快打·轻击%d", stage)
		return combat.Plan{Name: name, DurationMS: 500, Apply: func(ctx combat.Context) {
			ctx.Hit(combat.Hit{Name: name, Ratio: c.ratio("light", action) / 4})
			c.stage, c.nextHeavy = stage, 0
			if stage >= 2 {
				c.nextHeavy = min(stage, 3)
			}
		}}, nil
	case combat.Heavy:
		return c.heavy(ctx), nil
	case combat.E:
		if ms := ctx.Cooldown("e"); ms > 0 {
			return combat.Plan{}, fmt.Errorf("阿比突击冷却还剩 %d ms", ms)
		}
		return combat.Plan{Name: "阿比突击", DurationMS: 1000, Apply: func(ctx combat.Context) {
			ctx.Hit(combat.Hit{Name: "阿比突击", Ratio: c.ratio("e", action)})
			ctx.AddMarks("water", 2)
			c.stage, c.nextHeavy = 0, 2
			ctx.SetCooldown("e", 24000)
		}}, nil
	case combat.Q:
		key := "q"
		if markType(ctx, 1) != "" {
			key = "qBreak"
		}
		return combat.Plan{Name: "饿龙吐息", ResourceKey: key, DurationMS: 1000, Apply: func(ctx combat.Context) {
			c.stage, c.nextHeavy = 0, 0
			ctx.Hit(combat.Hit{Name: "饿龙吐息", Ratio: c.ratio("q", action)})
			consume(ctx, 1)
			ctx.Buff(combat.Buff{Key: "abi.breath", Name: "饿龙吐息·易伤", Target: "enemy", DurationMS: 20000, Vulnerability: c.ratio("vulnerability", action)})
		}}, nil
	case combat.Entry:
		if ctx.Cooldown("entry") > 0 {
			return combat.Plan{}, nil
		}
		return combat.Plan{Name: "阿比咆哮", DurationMS: 1000, Apply: func(ctx combat.Context) {
			ctx.Hit(combat.Hit{Name: "阿比咆哮", Ratio: c.ratio("entry", action)})
			if c.tuning >= 1 {
				ctx.Buff(combat.Buff{Key: "abi.guard", Name: "阿比咕噜噜", Target: "self", Poise: 1, Reduction: .80, DurationMS: 8000})
			}
			c.stage, c.nextHeavy = 0, 3
			ctx.SetCooldown("entry", 24000)
		}}, nil
	case combat.Exit:
		return combat.Plan{Apply: func(combat.Context) { c.stage, c.nextHeavy = 0, 0 }}, nil
	case combat.Kibo:
		return combat.Plan{}, nil
	default:
		return combat.Plan{}, fmt.Errorf("阿比不支持动作 %q", action)
	}
}

func (c *card) heavy(ctx combat.Context) combat.Plan {
	form := c.nextHeavy
	name, key := "阿比快打·重击", "heavy"
	if form == 2 {
		name, key = "阿比快打·重击第二型", "heavy2"
	}
	if form == 3 {
		name, key = "阿比快打·重击第三型", "heavy3"
		if markType(ctx, 2) != "" {
			key = "heavy3Break"
		}
	}
	return combat.Plan{Name: name, ResourceKey: key, DurationMS: 1000, Apply: func(ctx combat.Context) {
		c.stage, c.nextHeavy = 0, 0
		if form == 3 {
			for i, table := range []string{"heavy3a", "heavy3b", "heavy3c"} {
				ctx.Hit(combat.Hit{Name: fmt.Sprintf("%s·第%d段", name, i+1), Ratio: c.ratio(table, combat.Heavy)})
			}
			consume(ctx, 2)
		} else {
			ctx.Hit(combat.Hit{Name: name, Ratio: c.ratio(key, combat.Heavy)})
		}
		ctx.Buff(combat.Buff{Key: "abi.dragon", Name: "灵龙之息", Target: "enemy", DurationMS: 24000, BreakTaken: .30})
	}}
}
