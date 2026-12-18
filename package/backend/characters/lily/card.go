package lily

import (
	"fmt"
	"maple/characters/progression"
	"maple/combat"
)

type card struct {
	tuning      int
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

func (c *card) grantWill(ctx combat.Context) {
	duration := windDuration
	if c.tuning >= 1 {
		duration = 0
	}
	ctx.Buff(combat.Buff{Key: "lily.will", Name: "意志", Target: "active", DurationMS: duration})
}

// 意志可由队友继承，永久只取消超时，不取消成功防御后的消耗。木桩不主动攻击。
func (c *card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Kind != "precisionDefense" && sig.Kind != "perfectParry" {
		return
	}
	if !ctx.HasActiveBuff("lily.will") {
		return
	}
	ctx.RemoveBuff("lily.will")
	ctx.AddMarks("wind", 2)
	ctx.Buff(combat.Buff{Key: "lily.poise", Name: "意志·韧性", Target: "active", Poise: 1, DurationMS: 7000})
	if c.tuning >= 1 {
		ctx.Buff(combat.Buff{Key: "lily.oath", Name: "巡礼初誓", Target: "enemy", Element: "wind", Vulnerability: .15, DurationMS: 15000})
	}
	if c.tuning >= 4 {
		bonus := .10
		if c.tuning >= 6 {
			bonus = .15
		}
		ctx.Buff(combat.Buff{Key: "lily.radiance", Name: "意志·攻击力", Target: "active", Attack: bonus, DurationMS: 24000})
	}
}

func (c *card) Plan(ctx combat.Context, action combat.Action) (combat.Plan, error) {
	switch action {
	case combat.Light:
		stage := c.lightStage%len(lightBase) + 1
		name := fmt.Sprintf("皇家枪术·轻击%d", stage)
		return combat.Plan{Name: name, ResourceKey: fmt.Sprintf("light%d", stage), DurationMS: combat.FramesMS(lightFrames[stage-1]), Apply: func(ctx combat.Context) {
			c.lightStage = stage
			ctx.Hit(combat.Hit{Name: name, Ratio: progression.Ratio(lightBase[stage-1], c.skillLevels["light"])})
		}}, nil
	case combat.Heavy:
		return combat.Plan{Name: "皇家枪术·重击", DurationMS: combat.FramesMS(heavyFrames), Apply: func(ctx combat.Context) {
			c.lightStage = 0
			ctx.Hit(combat.Hit{Name: "皇家枪术·重击", Ratio: c.ratio(action)})
		}}, nil
	case combat.E:
		if remaining := ctx.Cooldown("e"); remaining > 0 {
			return combat.Plan{}, fmt.Errorf("不屈之心冷却还剩 %d ms", remaining)
		}
		return combat.Plan{Name: "不屈之心", DurationMS: combat.FramesMS(eFrames), Apply: func(ctx combat.Context) {
			c.lightStage = 0
			multiplier := 1.0
			if c.tuning >= 4 {
				multiplier += .20
			}
			if c.tuning >= 6 {
				multiplier += .20
			}
			ctx.Hit(combat.Hit{Name: "不屈之心", Ratio: c.ratio(action) * multiplier})
			ctx.AddMarks("wind", 1)
			c.grantWill(ctx)
			ctx.Buff(combat.Buff{Key: "lily.wind", Name: "不屈之心·风伤提升", Target: "team", Element: "wind", DurationMS: windDuration, Damage: windBonus})
			ctx.SetCooldown("e", skillCooldown)
		}}, nil
	case combat.Q:
		return combat.Plan{Name: "绝境高墙", DurationMS: combat.FramesMS(qFrames), TimeStop: qTimeStop, Apply: func(ctx combat.Context) {
			c.lightStage = 0
			ctx.Hit(combat.Hit{Name: "绝境高墙", Ratio: c.ratio(action)})
			ctx.AddMarks("wind", 3)
			c.grantWill(ctx)
		}}, nil
	case combat.Exit:
		if ctx.Cooldown("exit") > 0 {
			return combat.Plan{Apply: func(combat.Context) { c.lightStage = 0 }}, nil
		}
		return combat.Plan{Name: "骑士加护", Apply: func(ctx combat.Context) {
			c.lightStage = 0
			ctx.SetCooldown("exit", 24000)
			ctx.Buff(combat.Buff{Key: "lily.guard", Name: "守护", Target: "team", DurationMS: guardDuration, Reduction: c.ratio(action)})
			if c.tuning >= 2 {
				ctx.Buff(combat.Buff{Key: "lily.feather", Name: "随风绒羽", Target: "team", Element: "wind", Damage: .15, DurationMS: 15000})
			}
		}}, nil
	case combat.Entry, combat.Kibo:
		return combat.Plan{}, nil
	default:
		return combat.Plan{}, fmt.Errorf("莉莉不支持动作 %q", action)
	}
}
