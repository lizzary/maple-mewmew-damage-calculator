package hanyouyou

import (
	"fmt"
	"maple/combat"
)

type card struct {
	levels                   map[string]int
	lightStage, scorchStacks int
	secondHeavy, extraMark   bool
}

func (c *card) ratio(key string, a combat.Action) float64 {
	return skills[key][max(1, c.levels[string(a)])-1] / 100
}

func (c *card) scorch(ctx combat.Context, n int) {
	if !ctx.HasBuff("hanyouyou.scorch") {
		c.scorchStacks = 0
	}
	c.scorchStacks = min(2, c.scorchStacks+n)
	ctx.Buff(combat.Buff{Key: "hanyouyou.scorch", Name: "灼灼", Target: "team", DurationMS: 24000, Overlimit: float64(c.scorchStacks) * .08})
}

func (c *card) Plan(ctx combat.Context, a combat.Action) (combat.Plan, error) {
	switch a {
	case combat.Light:
		stage := c.lightStage%5 + 1
		name := fmt.Sprintf("鸢回影·轻击%d", stage)
		return combat.Plan{Name: name, DurationMS: 500, Apply: func(ctx combat.Context) {
			c.lightStage, c.secondHeavy = stage, false
			// 原生子弹及爆弹轨道未能还原全套五段的全部命中，按需求均分整套倍率。
			ctx.Hit(combat.Hit{Name: name, Ratio: c.ratio("light", a) / 5})
		}}, nil
	case combat.Heavy:
		second := c.secondHeavy
		key, name, count := "heavy", "鸢回影·重击一段", 4
		if second {
			key, name, count = "heavy2", "鸢回影·重击二段", 6
		}
		return combat.Plan{Name: name, ResourceKey: key, DurationMS: 1000, Apply: func(ctx combat.Context) {
			c.lightStage, c.secondHeavy = 0, !second
			ctx.Hit(combat.Hit{Name: name, Ratio: float64(count) * c.ratio("heavy", a)})
			if ctx.HasBuff("hanyouyou.fireworks") {
				ctx.Hit(combat.Hit{Name: "焰火·引爆", Ratio: 5 * c.ratio("fireworks", a)})
				ctx.ApplyResource(key + "Ignite")
				c.scorch(ctx, 1)
				// 火伤加成由当前主控继承，切人后立即转给下一位主控。
				ctx.Buff(combat.Buff{Key: "hanyouyou.fire", Name: "来点好玩的！", Target: "active", Element: "fire", Damage: .10, DurationMS: 24000})
			}
			if second && c.extraMark {
				ctx.AddMarks("fire", 1)
				c.extraMark = false
			}
		}}, nil
	case combat.E:
		if ms := ctx.Cooldown("e"); ms > 0 {
			return combat.Plan{}, fmt.Errorf("花照夜冷却还剩 %d ms", ms)
		}
		return combat.Plan{Name: "花照夜", DurationMS: 1000, Apply: func(ctx combat.Context) {
			c.lightStage, c.secondHeavy = 0, false
			c.extraMark = true
			ctx.Hit(combat.Hit{Name: "花照夜", Ratio: c.ratio("e", a)})
			ctx.AddMarks("fire", 1)
			ctx.Buff(combat.Buff{Key: "hanyouyou.fireworks", Name: "焰火", Target: "enemy", DurationMS: 10000})
			ctx.SetCooldown("e", 24000)
		}}, nil
	case combat.Q:
		return combat.Plan{Name: "沐星雨", DurationMS: 1000, Apply: func(ctx combat.Context) {
			c.lightStage, c.secondHeavy = 0, false
			// 1 级由六次 40% 和一次 150% 构成，正文为七段合计倍率。
			ctx.Hit(combat.Hit{Name: "沐星雨", Ratio: c.ratio("q", a)})
			ctx.AddMarks("fire", 3)
			c.scorch(ctx, 2)
			ctx.Buff(combat.Buff{Key: "hanyouyou.starRain", Name: "沐星雨·超限强度", Target: "team", DurationMS: 15000, Overlimit: .24})
		}}, nil
	case combat.Exit:
		if ctx.Cooldown("exit") > 0 {
			return combat.Plan{Apply: func(combat.Context) { c.lightStage, c.secondHeavy = 0, false }}, nil
		}
		return combat.Plan{Name: "缚风烟", Apply: func(ctx combat.Context) {
			c.lightStage, c.secondHeavy = 0, false
			ctx.Hit(combat.Hit{Name: "缚风烟", Element: "wood", Ratio: c.ratio("exit", a)})
			ctx.AddMarks("fire", 1)
			ctx.SetCooldown("exit", 24000)
		}}, nil
	case combat.Entry, combat.Kibo:
		return combat.Plan{}, nil
	default:
		return combat.Plan{}, fmt.Errorf("寒悠悠不支持动作 %q", a)
	}
}
