package ruby

import (
	"fmt"
	"maple/combat"
)

type card struct {
	skillLevels                            map[string]int
	ammo, stage, enhancedStage, heatStacks int
	ready                                  bool
	heavyWindow                            int
}

func (c *card) ratio(table string, a combat.Action) float64 {
	return skills[table][max(1, c.skillLevels[string(a)])-1] / 100
}

func (c *card) heat(ctx combat.Context, n int) {
	if !ctx.HasBuff("ruby.heat") {
		c.heatStacks = 0
	}
	c.heatStacks = min(6, c.heatStacks+n)
	ctx.Buff(combat.Buff{Key: "ruby.heat", Name: "红温", Target: "self", DurationMS: 22000, CritRate: .04 * float64(c.heatStacks)})
}

func (c *card) prepare(ready bool) {
	c.ready = ready
	c.stage, c.enhancedStage, c.heavyWindow = 0, 0, 0
}

func (c *card) consume(ctx combat.Context, element string) int {
	spent := ctx.ConsumeMarks(element, 1)
	if spent > 0 {
		ctx.Burst(element, spent)
		c.ammo = 12 // 以一次十二段强化连射为满匣，初始弹药按零处理。
	}
	return spent
}

func (c *card) Plan(ctx combat.Context, a combat.Action) (combat.Plan, error) {
	switch a {
	case combat.Light:
		enhanced := c.ready && (c.heavyWindow == 0 || ctx.Now() < c.heavyWindow) && (c.ammo > 0 || ctx.HasBuff("ruby.unlimited"))
		key := fmt.Sprintf("light%d", c.stage%3+1)
		name := fmt.Sprintf("灵感的火花·轻击%d", c.stage%3+1)
		if enhanced {
			key = "empowered"
			name = fmt.Sprintf("灵感的火花·强化普攻%d", c.enhancedStage+1)
		}
		return combat.Plan{Name: name, DurationMS: 500, ResourceKey: key, Apply: func(ctx combat.Context) {
			ratio := c.ratio(key, a)
			if enhanced {
				// 未确认十二段各自的命中数，按整套倍率均分。施放获得的红温计入本段命中。
				ratio /= 12
				if !ctx.HasBuff("ruby.unlimited") {
					c.ammo = max(0, c.ammo-1)
				}
				c.heat(ctx, 1)
				c.enhancedStage++
				c.heavyWindow = 0
				if c.enhancedStage >= 12 {
					c.prepare(false)
				}
			} else {
				c.prepareNormal()
			}
			bonus := 0.0
			if ctx.HasBuff("ruby.heat") {
				bonus = .04 * float64(c.heatStacks)
			}
			ctx.Hit(combat.Hit{Name: name, Ratio: ratio, Bonus: bonus})
		}}, nil
	case combat.Heavy:
		return combat.Plan{Name: "灵感的火花·装填", DurationMS: 1000, Apply: func(ctx combat.Context) {
			c.prepare(true)
			c.heavyWindow = ctx.Now() + 4000
			c.ammo = min(12, c.ammo+1)
			c.heat(ctx, 1)
			if ctx.Cooldown("heavyMark") == 0 {
				ctx.AddMarks("fire", 1)
				ctx.SetCooldown("heavyMark", 10000)
			}
		}}, nil
	case combat.E:
		if ctx.Cooldown("e") > 0 {
			return combat.Plan{}, fmt.Errorf("艺术的舞曲冷却还剩 %d ms", ctx.Cooldown("e"))
		}
		return combat.Plan{Name: "艺术的舞曲", DurationMS: 1000, Apply: func(ctx combat.Context) {
			ctx.Hit(combat.Hit{Name: "艺术的舞曲", Ratio: c.ratio("e", a)})
			c.consume(ctx, "fire")
			c.prepare(true)
			ctx.SetCooldown("e", 16000)
		}}, nil
	case combat.Q:
		return combat.Plan{Name: "封印，解除！", DurationMS: 1000, Apply: func(ctx combat.Context) {
			c.heat(ctx, 6)
			ctx.Hit(combat.Hit{Name: "封印，解除！", Ratio: c.ratio("q", a)})
			spent := c.consume(ctx, "thunder") + c.consume(ctx, "fire")
			if spent > 0 {
				ctx.Buff(combat.Buff{Key: "ruby.unlimited", Name: "无限弹药", Target: "self", DurationMS: 5000 * spent})
			}
			c.prepare(true)
		}}, nil
	case combat.Entry:
		if ctx.Cooldown("entry") > 0 {
			return combat.Plan{}, nil
		}
		return combat.Plan{Name: "一瞬的灼热", DurationMS: 1000, Apply: func(ctx combat.Context) {
			ctx.Hit(combat.Hit{Name: "一瞬的灼热", Ratio: c.ratio("entry", a)})
			c.consume(ctx, "thunder")
			c.prepare(true)
			ctx.SetCooldown("entry", 16000)
		}}, nil
	case combat.Exit:
		return combat.Plan{Apply: func(combat.Context) { c.prepare(false) }}, nil
	case combat.Kibo:
		return combat.Plan{}, nil
	default:
		return combat.Plan{}, fmt.Errorf("红宝石不支持动作 %q", a)
	}
}

func (c *card) prepareNormal() {
	c.heavyWindow, c.enhancedStage = 0, 0
	c.stage = c.stage%3 + 1
	c.ready = c.stage == 3
}
