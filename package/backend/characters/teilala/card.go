package teilala

import (
	"fmt"

	"maple/characters/progression"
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
		stage := c.stage%len(lightParts) + 1
		name := fmt.Sprintf("狼行焰影·轻击%d", stage)
		responseFrame := [...]int{9, 7, 7, 9, 29}[stage-1]
		return combat.Plan{Name: name, DurationMS: combat.FramesMS(lightFrames[stage-1]), ResourceKey: fmt.Sprintf("light%d", stage), KiboResponseFrame: responseFrame, Apply: func(ctx combat.Context) {
			c.stage = stage
			ctx.Hit(combat.Hit{Name: name, Ratio: progression.Ratio(lightParts[stage-1], c.levels["light"])})
			if stage == 5 {
				// 108001296 监听 10800105 命中即获得炽腾。仅 108001293 的超限分支要求火印。
				ctx.Burst("fire", ctx.ConsumeMarks("fire", 1))
				c.empower(ctx)
			}
		}}, nil
	case combat.Heavy:
		if ctx.Now() < c.empoweredUntil {
			guard := &combat.Buff{Key: "teilala.guard", Name: "狼行焰影·派生重击", Target: "self", Poise: 1}
			return combat.Plan{Name: "狼行焰影·派生重击", ResourceKey: combat.ManualResource, DurationMS: combat.FramesMS(derivedHeavyFrames), Healing: true, During: guard, Apply: func(ctx combat.Context) {
				c.stage, c.empoweredUntil = 0, 0
				// 长按默认打满整套，木桩轴中逐击治疗合并记录。
				ctx.Hit(combat.Hit{Name: "狼行焰影·派生重击", Ratio: c.ratio("derivedHeavy", action)})
				ctx.ApplyResource("derivedHeavy")
				ctx.ApplyResource("derivedEnd")
				ctx.Log("派生重击·治疗自身")
				// 10800110 长按轨的十二刺和四击收尾均注入 108001192，函数 101 取实时攻击的 2%。
				ctx.Heal(combat.Heal{Name: "狼行焰影·派生重击", Action: action, TargetSlot: ctx.Slot(), Amount: 16 * .02 * ctx.Attack()})
				ctx.Burst("fire", ctx.ConsumeMarks("fire", 1))
				if c.tuning >= 4 {
					// 108001287 只监听 185/187：第 19 至 118 帧每 9 帧一次，不含收尾。
					ctx.RestoreEnergy(12)
					ctx.Buff(combat.Buff{Key: "teilala.pierce", Name: "山地之势", Target: "self", DurationMS: 24000, DefensePenetration: .20})
				}
			}}, nil
		}
		return combat.Plan{Name: "狼行焰影·重击", DurationMS: combat.FramesMS(heavyFrames), Apply: func(ctx combat.Context) {
			c.stage = 0
			ctx.Hit(combat.Hit{Name: "狼行焰影·重击", Ratio: c.ratio("heavy", action)})
		}}, nil
	case combat.E:
		if left := ctx.Cooldown("e"); left > 0 {
			return combat.Plan{}, fmt.Errorf("跃空行枪冷却还剩 %d ms", left)
		}
		return combat.Plan{Name: "跃空行枪", DurationMS: combat.FramesMS(eFrames), KiboResponseFrame: 17, Apply: func(ctx combat.Context) {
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
		return combat.Plan{Name: "灼焰烈舞", DurationMS: combat.FramesMS(qFrames), TimeStop: qTimeStop, ResourceKey: combat.ManualResource, Apply: func(ctx combat.Context) {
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
		return combat.Plan{Name: "奔野之狼", DurationMS: combat.FramesMS(entryFrames), TimeStop: entryTimeStop, Apply: func(ctx combat.Context) {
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
