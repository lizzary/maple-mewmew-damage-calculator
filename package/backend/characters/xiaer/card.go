package xiaer

import (
	"fmt"
	"maple/combat"
)

type card struct {
	tuning, nextRefund int
	skillLevels        map[string]int
	lightStage         int
	courageUntil       int
	enhancedUntil      int
}

func (c *card) ratio(table string, skill combat.Action) float64 {
	return skills[table][max(1, c.skillLevels[string(skill)])-1] / 100
}

func (c *card) courage(ctx combat.Context) {
	c.courageUntil = ctx.Now() + 8000
	if c.tuning >= 2 {
		ctx.Buff(combat.Buff{Key: "xiaer.crown", Name: "佩戴忠诚之冠", Target: "self", Element: "light", ElementalDamage: .10, DurationMS: 15000})
	}
	ctx.Log("获得勇毅")
	deadline := c.courageUntil
	ctx.After(8000, func(ctx combat.Context) {
		if c.courageUntil == deadline {
			c.courageUntil = 0
			ctx.Log("勇毅结束")
		}
	})
}

func (c *card) Plan(ctx combat.Context, action combat.Action) (combat.Plan, error) {
	switch action {
	case combat.Light:
		stage := c.lightStage%6 + 1
		name := fmt.Sprintf("流水贯石·轻击%d", stage)
		return combat.Plan{Name: name, ResourceKey: fmt.Sprintf("light%d", stage), DurationMS: 500, Apply: func(ctx combat.Context) {
			c.lightStage = stage
			ctx.Hit(combat.Hit{Name: name, Ratio: c.ratio("light", action) / 6})
			if stage == 6 {
				c.courage(ctx)
				ctx.AddMarks("water", 1)
			}
		}}, nil
	case combat.Heavy:
		// 统一按满蓄力输入。形态在起手选定，印记条件在命中时检查。
		if ctx.Now() < c.courageUntil {
			return combat.Plan{Name: "流水贯石·投枪", ResourceKey: combat.ManualResource, DurationMS: 1000, Apply: func(ctx combat.Context) {
				factor := 1.0
				if c.tuning >= 2 {
					factor = 1.15
				}
				ratio := c.ratio("spear", action) * factor
				if ctx.Now() < c.enhancedUntil && (ctx.Marks("water") >= 2 || ctx.Marks("light") >= 2) {
					ratio *= 4
				}
				ctx.Hit(combat.Hit{Name: "流水贯石·投枪", Element: "light", Ratio: ratio})
				ctx.ApplyResource("spear")
				if c.tuning >= 1 {
					// 109002420 × 4 + 109002421 × 1；追加连击不吃主投枪的印记倍率。
					ctx.Hit(combat.Hit{Name: "流水贯石·投枪连击", Element: "light", Ratio: c.ratio("combo", action) * factor})
					ctx.ApplyResource("combo")
				}
				if c.tuning >= 4 && ctx.Now() >= c.nextRefund {
					c.nextRefund = ctx.Now() + 10000
					ctx.RestoreFixedEnergy(3) // 109002425，投枪直给不受回复增幅影响。
					if left := ctx.Cooldown("e"); left > 0 {
						combat.SetRemainingSkillCooldown(ctx, max(0, left-1000))
					}
				}
				c.lightStage = 4
				c.courageUntil = 0
				ctx.Log("投枪消耗勇毅")
			}}, nil
		}
		return combat.Plan{Name: "流水贯石·重击", DurationMS: 1000, Apply: func(ctx combat.Context) {
			c.lightStage = 0
			ctx.Hit(combat.Hit{Name: "流水贯石·重击", Element: "light", Ratio: 2 * c.ratio("heavy", action)})
		}}, nil
	case combat.E, combat.Q:
		name := "旋光"
		if action == combat.Q {
			name = "恒世之枪"
		} else if left := ctx.Cooldown("e"); left > 0 {
			return combat.Plan{}, fmt.Errorf("旋光冷却还剩 %d ms", left)
		}
		return combat.Plan{Name: name, DurationMS: 1000, Apply: func(ctx combat.Context) {
			c.lightStage = 0
			ctx.Hit(combat.Hit{Name: name, Element: "light", Ratio: c.ratio(string(action), action)})
			c.courage(ctx)
			c.enhancedUntil = ctx.Now() + 8000
			if action == combat.Q {
				ctx.AddMarks("light", 1)
			} else {
				ctx.Buff(combat.Buff{Key: "xiaer.pegasus", Name: "天马骑士", Target: "self", Attack: 0.20, DurationMS: 16000})
				ctx.SetCooldown("e", 16000)
			}
		}}, nil
	case combat.Entry:
		if ctx.Cooldown("entry") > 0 {
			return combat.Plan{}, nil
		}
		return combat.Plan{Name: "踏波", DurationMS: 1000, Apply: func(ctx combat.Context) {
			c.lightStage = 4
			ctx.Hit(combat.Hit{Name: "踏波", Element: "light", Ratio: c.ratio("entry", action)})
			ctx.SetCooldown("entry", 24000)
		}}, nil
	case combat.Exit:
		return combat.Plan{Apply: func(combat.Context) { c.lightStage = 0 }}, nil
	case combat.Kibo:
		return combat.Plan{}, nil
	default:
		return combat.Plan{}, fmt.Errorf("夏儿不支持动作 %q", action)
	}
}
