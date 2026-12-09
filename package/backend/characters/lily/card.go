package lily

import (
	"fmt"
	"maple/combat"
)

type card struct {
	skillLevels map[string]int
	lightStage  int
}

func (c *card) ratio(action combat.Action) float64 {
	key := string(action)
	level := c.skillLevels[key]
	if level == 0 {
		level = 1
	}
	return skills[key][level-1] / 100
}

// 木桩不会攻击。「意志」可以在主控之间继承，精准防御及反击的受击条件不会触发。
func grantWill(ctx combat.Context) {
	ctx.Buff(combat.Buff{Key: "lily.will", Name: "意志", Target: "active", DurationMS: windDuration})
}

func (c *card) Plan(ctx combat.Context, action combat.Action) (combat.Plan, error) {
	switch action {
	case combat.Light:
		stage := c.lightStage%lightStages + 1
		name := fmt.Sprintf("皇家枪术·轻击%d", stage)
		return combat.Plan{Name: name, ResourceKey: fmt.Sprintf("light%d", stage), DurationMS: 500, Apply: func(ctx combat.Context) {
			c.lightStage = stage
			ctx.Hit(combat.Hit{Name: name, Ratio: c.ratio(action) / lightStages})
		}}, nil
	case combat.Heavy:
		return combat.Plan{Name: "皇家枪术·重击", DurationMS: 1000, Apply: func(ctx combat.Context) {
			c.lightStage = 0
			ctx.Hit(combat.Hit{Name: "皇家枪术·重击", Ratio: c.ratio(action)})
		}}, nil
	case combat.E:
		if remaining := ctx.Cooldown("e"); remaining > 0 {
			return combat.Plan{}, fmt.Errorf("不屈之心冷却还剩 %d ms", remaining)
		}
		return combat.Plan{Name: "不屈之心", DurationMS: 1000, Apply: func(ctx combat.Context) {
			c.lightStage = 0
			ctx.Hit(combat.Hit{Name: "不屈之心", Ratio: c.ratio(action)})
			ctx.AddMarks("wind", 1)
			grantWill(ctx)
			ctx.Buff(combat.Buff{Key: "lily.wind", Name: "不屈之心·风伤提升", Target: "team", Element: "wind", DurationMS: windDuration, Damage: windBonus})
			ctx.SetCooldown("e", skillCooldown)
		}}, nil
	case combat.Q:
		return combat.Plan{Name: "绝境高墙", DurationMS: 1000, Apply: func(ctx combat.Context) {
			c.lightStage = 0
			ctx.Hit(combat.Hit{Name: "绝境高墙", Ratio: c.ratio(action)})
			ctx.AddMarks("wind", 3)
			grantWill(ctx)
		}}, nil
	case combat.Exit:
		if ctx.Cooldown("exit") > 0 {
			return combat.Plan{Apply: func(combat.Context) { c.lightStage = 0 }}, nil
		}
		return combat.Plan{Name: "骑士加护", Apply: func(ctx combat.Context) {
			c.lightStage = 0
			ctx.SetCooldown("exit", 24000)
			ctx.Buff(combat.Buff{Key: "lily.guard", Name: "守护", Target: "team", DurationMS: guardDuration, Reduction: c.ratio(action)})
		}}, nil
	case combat.Entry, combat.Kibo:
		return combat.Plan{}, nil
	default:
		return combat.Plan{}, fmt.Errorf("莉莉不支持动作 %q", action)
	}
}
