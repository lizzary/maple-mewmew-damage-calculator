package teilala

import (
	"fmt"

	"maple/combat"
)

type card struct {
	tuning, stacks int
	levels         map[string]int
	stage          int
	empoweredUntil int
}

func (c *card) ratio(key string, action combat.Action) float64 {
	return skills[key][max(1, c.levels[string(action)])-1] / 100
}

func (c *card) empower(ctx combat.Context) {
	c.empoweredUntil = ctx.Now() + 15000
	ctx.Log("获得炽腾")
	ctx.RestoreEnergy(3)
	ctx.Buff(combat.Buff{Key: "teilala.hunter", Name: "最强猎人", Target: "self", DurationMS: 15000, Defense: .30})
	if c.tuning >= 2 {
		ctx.Buff(combat.Buff{Key: "teilala.forest", Name: "林地之息", Target: "self", DurationMS: 15000, Attack: .08})
	}
	if c.tuning >= 6 {
		if !ctx.HasBuff("teilala.fang") {
			c.stacks = 0
		}
		c.stacks = min(3, c.stacks+1)
		ctx.Buff(combat.Buff{Key: "teilala.fang", Name: "夏露露之牙", Target: "self", DurationMS: 24000, Overlimit: .04 * float64(c.stacks)})
	}
}

func (c *card) Plan(ctx combat.Context, action combat.Action) (combat.Plan, error) {
	switch action {
	case combat.Light:
		stage := c.stage%5 + 1
		name := fmt.Sprintf("狼行焰影·轻击%d", stage)
		return combat.Plan{Name: name, DurationMS: 500, ResourceKey: fmt.Sprintf("light%d", stage), Apply: func(ctx combat.Context) {
			c.stage = stage
			// 伤害沿用五段均分，回能和削韧分别取各段命中表。
			ctx.Hit(combat.Hit{Name: name, Ratio: c.ratio("light", action) / 5})
			if stage == 5 && ctx.ConsumeMarks("fire", 1) > 0 {
				ctx.Burst("fire", 1)
				c.empower(ctx)
			}
		}}, nil
	case combat.Heavy:
		if ctx.Now() < c.empoweredUntil {
			return combat.Plan{Name: "狼行焰影·派生重击", ResourceKey: combat.ManualResource, DurationMS: 1000, Healing: true, Apply: func(ctx combat.Context) {
				c.stage, c.empoweredUntil = 0, 0
				// 长按默认打满整套，按项目统一动作时长结算。木桩轴中，逐击治疗合并记录。
				ctx.Hit(combat.Hit{Name: "狼行焰影·派生重击", Ratio: c.ratio("derivedHeavy", action)})
				ctx.ApplyResource("derivedHeavy")
				ctx.ApplyResource("derivedEnd")
				ctx.Log("派生重击·治疗自身")
				// 保留现有治疗触发和受益槽位，名义治疗量仍按缺失处理。
				ctx.Heal(combat.Heal{Name: "狼行焰影·派生重击", Action: action, TargetSlot: ctx.Slot(), Amount: combat.Missing})
				ctx.Burst("fire", ctx.ConsumeMarks("fire", 1))
				if c.tuning >= 4 {
					// 108001287 只监听 185/187：第 19 至 118 帧每 9 帧一次，不含收尾。
					ctx.RestoreEnergy(12)
					ctx.Buff(combat.Buff{Key: "teilala.pierce", Name: "山地之势", Target: "self", DurationMS: 24000, DefensePenetration: .20})
				}
			}}, nil
		}
		return combat.Plan{Name: "狼行焰影·重击", DurationMS: 1000, Apply: func(ctx combat.Context) {
			c.stage = 0
			ctx.Hit(combat.Hit{Name: "狼行焰影·重击", Ratio: c.ratio("heavy", action)})
		}}, nil
	case combat.E:
		if left := ctx.Cooldown("e"); left > 0 {
			return combat.Plan{}, fmt.Errorf("跃空行枪冷却还剩 %d ms", left)
		}
		return combat.Plan{Name: "跃空行枪", DurationMS: 1000, Apply: func(ctx combat.Context) {
			c.stage = 0
			ctx.Hit(combat.Hit{Name: "跃空行枪", Ratio: c.ratio("e", action)})
			ctx.AddMarks("fire", 1)
			if c.tuning >= 2 {
				ctx.AddMarks("wind", 1)
			}
			c.empower(ctx)
			ctx.SetCooldown("e", 16000)
		}}, nil
	case combat.Q:
		return combat.Plan{Name: "灼焰烈舞", DurationMS: 1000, ResourceKey: combat.ManualResource, Apply: func(ctx combat.Context) {
			c.stage = 0
			ctx.Hit(combat.Hit{Name: "灼焰烈舞·火", Ratio: c.ratio("q", action)})
			ctx.ApplyResource("q")
			ctx.Hit(combat.Hit{Name: "灼焰烈舞·风", Element: "wind", Ratio: c.ratio("qWind", action)})
			ctx.ApplyResource("qWind")
			for _, element := range []string{"fire", "wind"} {
				ctx.BurstOnce(element, ctx.ConsumeMarks(element, 2))
			}
			ctx.Buff(combat.Buff{Key: "teilala.strength", Name: "灼焰烈舞·超限强度", Target: "self", DurationMS: 15000, Overlimit: c.ratio("qStrength", action)})
			c.empower(ctx)
		}}, nil
	case combat.Entry:
		if ctx.Cooldown("entry") > 0 {
			return combat.Plan{}, nil
		}
		return combat.Plan{Name: "奔野之狼", DurationMS: 1000, Apply: func(ctx combat.Context) {
			ctx.Hit(combat.Hit{Name: "奔野之狼", Ratio: c.ratio("entry", action)})
			ctx.AddMarks("fire", 1)
			c.empower(ctx)
			ctx.SetCooldown("entry", 24000)
		}}, nil
	case combat.Exit:
		return combat.Plan{Apply: func(combat.Context) { c.stage = 0 }}, nil
	case combat.Kibo:
		return combat.Plan{}, nil
	default:
		return combat.Plan{}, fmt.Errorf("忒拉拉不支持动作 %q", action)
	}
}
