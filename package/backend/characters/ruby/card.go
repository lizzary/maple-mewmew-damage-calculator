package ruby

import (
	"fmt"
	"maple/combat"
)

type card struct {
	tuning, penetrationStacks              int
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
	limit, damage := 6, 0.0
	if c.tuning >= 4 {
		limit, damage = 9, .02
	}
	c.heatStacks = min(limit, c.heatStacks+n)
	stacks := float64(c.heatStacks)
	ctx.Buff(combat.Buff{Key: "ruby.heat", Name: "红温", Target: "self", DurationMS: 22000, CritRate: .04 * stacks, Damage: damage * stacks})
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
		if c.tuning >= 1 {
			// 103002442 的派生窗口与 103002419 的暴伤有独立时长。
			ctx.Buff(combat.Buff{Key: "ruby.seventh", Name: "强化普攻·第七段起手", Target: "self", DurationMS: 1000})
			ctx.Buff(combat.Buff{Key: "ruby.dawn", Name: "火焰在黎明前低语", Target: "self", CritDamage: .20, DurationMS: 15000})
		}
	}
	return spent
}

func (c *card) Plan(ctx combat.Context, a combat.Action) (combat.Plan, error) {
	switch a {
	case combat.Light:
		enhanced := c.ready && (c.heavyWindow == 0 || ctx.Now() < c.heavyWindow) && (c.ammo > 0 || ctx.HasBuff("ruby.unlimited"))
		key := fmt.Sprintf("light%d", c.stage%3+1)
		name := fmt.Sprintf("灵感的火花·轻击%d", c.stage%3+1)
		stage := c.enhancedStage + 1
		if enhanced {
			if stage == 1 && ctx.HasBuff("ruby.seventh") {
				stage = 7
			}
			key = "empowered"
			name = fmt.Sprintf("灵感的火花·强化普攻%d", stage)
		}
		resource := key
		if enhanced && stage >= 7 {
			resource = "empoweredLate"
		}
		return combat.Plan{Name: name, DurationMS: 500, ResourceKey: resource, Apply: func(ctx combat.Context) {
			ratio := c.ratio(key, a)
			if enhanced {
				// 伤害沿用十二段均分，削韧和回能按前六段各三击、后六段各四击。
				ratio /= 12
				if c.tuning >= 6 {
					ratio *= 1.15
				}
				if !ctx.HasBuff("ruby.unlimited") {
					c.ammo = max(0, c.ammo-1)
				}
				c.heat(ctx, 1)
				c.enhancedStage = stage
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
			if enhanced && c.tuning >= 6 && c.penetrationStacks < 50 {
				c.penetrationStacks++
				ctx.Buff(combat.Buff{Key: "ruby.poem", Name: "未尽的橘红色诗篇", Target: "self", DefensePenetration: .006 * float64(c.penetrationStacks)})
			}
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
			stacks, perMarkMS := 6, 5000
			if c.tuning >= 4 {
				stacks += 3
			}
			c.heat(ctx, stacks)
			ctx.Hit(combat.Hit{Name: "封印，解除！", Ratio: c.ratio("q", a)})
			spent := c.consume(ctx, "thunder") + c.consume(ctx, "fire")
			if c.tuning >= 2 {
				perMarkMS += 2000
				ctx.Buff(combat.Buff{Key: "ruby.oath", Name: "光与影交错的誓言", Target: "self", Attack: .10, DurationMS: 30000})
			}
			if spent > 0 {
				ctx.Buff(combat.Buff{Key: "ruby.unlimited", Name: "无限弹药", Target: "self", DurationMS: perMarkMS * spent})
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
