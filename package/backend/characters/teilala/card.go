package teilala

import (
	"fmt"

	"maple/combat"
)

type card struct {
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
}

func (c *card) Plan(ctx combat.Context, action combat.Action) (combat.Plan, error) {
	switch action {
	case combat.Light:
		stage := c.stage%5 + 1
		name := fmt.Sprintf("狼行焰影·轻击%d", stage)
		return combat.Plan{Name: name, DurationMS: 500, Apply: func(ctx combat.Context) {
			c.stage = stage
			// 原生左右手命中组未能闭合整套倍率，轻击五段均分。
			ctx.Hit(combat.Hit{Name: name, Ratio: c.ratio("light", action) / 5})
			if stage == 5 && ctx.ConsumeMarks("fire", 1) > 0 {
				ctx.Burst("fire", 1)
				c.empower(ctx)
			}
		}}, nil
	case combat.Heavy:
		if ctx.Now() < c.empoweredUntil {
			return combat.Plan{Name: "狼行焰影·派生重击", ResourceKey: "derivedHeavy", DurationMS: 1000, Healing: true, Apply: func(ctx combat.Context) {
				c.stage, c.empoweredUntil = 0, 0
				// 长按默认打满整套，按项目统一动作时长结算。木桩轴中，逐击治疗合并记录。
				ctx.Hit(combat.Hit{Name: "狼行焰影·派生重击", Ratio: c.ratio("derivedHeavy", action)})
				ctx.Log("派生重击·治疗自身")
				// 未知命中段数，保留治疗触发和受益槽位。
				ctx.Heal(combat.Heal{Name: "狼行焰影·派生重击", Action: action, TargetSlot: ctx.Slot(), Amount: combat.Missing})
				ctx.Burst("fire", ctx.ConsumeMarks("fire", 1))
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
			c.empower(ctx)
			ctx.SetCooldown("e", 16000)
		}}, nil
	case combat.Q:
		return combat.Plan{Name: "灼焰烈舞", DurationMS: 1000, Apply: func(ctx combat.Context) {
			c.stage = 0
			ctx.Hit(combat.Hit{Name: "灼焰烈舞·火", Ratio: c.ratio("q", action)})
			ctx.Hit(combat.Hit{Name: "灼焰烈舞·风", Element: "wind", Ratio: c.ratio("qWind", action)})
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
