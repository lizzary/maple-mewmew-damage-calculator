package maple

import (
	"fmt"

	"maple/combat"
)

const comboKey = "maple.combo"

type card struct {
	skillLevels     map[string]int
	lightStage      int
	secondSpinUntil int
	passiveUntil    int
	passiveStacks   int
}

func (c *card) ratio(table string, action combat.Action) float64 {
	level := max(1, c.skillLevels[string(action)])
	return skills[table][level-1] / 100
}

func grantCombo(ctx combat.Context) {
	ctx.Buff(combat.Buff{Key: comboKey, Name: "喵喵连击", Target: "self", DurationMS: comboDuration})
}

func hit(ctx combat.Context, name string, ratio float64) {
	ctx.Hit(combat.Hit{Name: name, Ratio: ratio})
	if ctx.HasBuff(comboKey) {
		ctx.Hit(combat.Hit{Name: "喵喵连击", True: true, Ratio: trueRatio})
	}
}

// 天赋技「喵呜斗志」的两种元素加成共享层数和刷新时间。
func (c *card) grantPassive(ctx combat.Context) {
	if ctx.Now() >= c.passiveUntil {
		c.passiveStacks = 0
	}
	c.passiveStacks = min(passiveCap, c.passiveStacks+1)
	c.passiveUntil = ctx.Now() + boostDuration
	for _, element := range []string{"light", "wood"} {
		ctx.Buff(combat.Buff{Key: "maple.passive." + element, Name: "喵呜斗志", Target: "team", Element: element, Damage: passiveStep * float64(c.passiveStacks), DurationMS: boostDuration})
	}
}

func (c *card) Plan(ctx combat.Context, action combat.Action) (combat.Plan, error) {
	switch action {
	case combat.Light:
		stage := c.lightStage%lightStages + 1
		name := fmt.Sprintf("星喵舞步·轻击%d", stage)
		return combat.Plan{Name: name, DurationMS: 500, Apply: func(ctx combat.Context) {
			c.lightStage = stage
			hit(ctx, name, c.ratio("light", action)/lightStages)
		}}, nil
	case combat.Heavy:
		return combat.Plan{Name: "星喵舞步·重击", DurationMS: 1000, Apply: func(ctx combat.Context) {
			c.lightStage = 0
			grantCombo(ctx)
			// 满额重击按五次接触结算，Lv.1 总倍率 30%，单次接触 6%。
			for i := 0; i < heavyHits; i++ {
				hit(ctx, "星喵舞步·重击", c.ratio("heavy", action)/heavyHits)
			}
		}}, nil
	case combat.E:
		return c.spin(ctx)
	case combat.Q:
		hadCombo := ctx.HasBuff(comboKey)
		return combat.Plan{Name: "肉垫冲击", DurationMS: 1000, Apply: func(ctx combat.Context) {
			c.lightStage = 0
			hit(ctx, "肉垫冲击", c.ratio("q", action))
			ctx.AddMarks("light", 2)
			ctx.AddMarks("wood", 1)
			if hadCombo {
				c.grantPassive(ctx)
			}
			grantCombo(ctx)
			ctx.Buff(combat.Buff{Key: "maple.field", Name: "肉垫冲击·法阵", Target: "active", Overlimit: fieldBoost, DurationMS: fieldSeconds * 1000, LingerMS: fieldLinger})
			for second := 1; second <= fieldSeconds; second++ {
				ctx.After(second*1000, func(ctx combat.Context) { hit(ctx, "肉垫冲击·法阵", c.ratio("qField", action)) })
			}
		}}, nil
	case combat.Exit:
		// 即使离场技能冷却，切人仍中断枫糖的普通攻击连段。
		if ctx.Cooldown("exit") > 0 {
			return combat.Plan{Apply: func(combat.Context) { c.lightStage = 0 }}, nil
		}
		return combat.Plan{Name: "元气鼓舞", Apply: func(ctx combat.Context) {
			c.lightStage = 0
			hit(ctx, "元气鼓舞", c.ratio("exit", action))
			ctx.AddMarks("light", 1)
			ctx.SetCooldown("exit", exitCooldown)
		}}, nil
	case combat.Entry, combat.Kibo:
		return combat.Plan{}, nil
	default:
		return combat.Plan{}, fmt.Errorf("枫糖不支持动作 %q", action)
	}
}

func (c *card) spin(ctx combat.Context) (combat.Plan, error) {
	hadCombo := ctx.HasBuff(comboKey)
	if ctx.Now() < c.secondSpinUntil {
		return combat.Plan{Name: "闪亮旋风·第二段", ResourceKey: "e2", DurationMS: 1000, Apply: func(ctx combat.Context) {
			c.lightStage = 0
			c.secondSpinUntil = 0
			// 原生动作有七次命中，每次都可以触发一次喵喵连击。
			for i := 0; i < spinHits; i++ {
				hit(ctx, "闪亮旋风·第二段", c.ratio("e", combat.E)/spinHits)
			}
			ctx.Buff(combat.Buff{Key: "maple.spin.damage", Name: "闪亮旋风·增伤", Target: "team", Damage: spinBoost, DurationMS: boostDuration})
			ctx.AddMarks("light", 1)
			if hadCombo {
				c.grantPassive(ctx)
			}
		}}, nil
	}
	if remaining := ctx.Cooldown("e"); remaining > 0 {
		return combat.Plan{}, fmt.Errorf("闪亮旋风冷却还剩 %d ms", remaining)
	}
	return combat.Plan{Name: "闪亮旋风", DurationMS: 1000, Apply: func(ctx combat.Context) {
		c.lightStage = 0
		ctx.SetCooldown("e", skillCooldown)
		ctx.Buff(combat.Buff{Key: "maple.spin.attack", Name: "闪亮旋风·攻击提升", Target: "team", Attack: spinBoost, DurationMS: boostDuration})
		ctx.AddMarks("light", 1)
		if hadCombo {
			c.secondSpinUntil = ctx.Now() + spinWindow
			c.grantPassive(ctx)
		}
	}}, nil
}
