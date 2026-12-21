package hanyouyou

import (
	"fmt"
	"maple/characters/progression"
	"maple/combat"
)

type card struct {
	tuning, fullyChargedAt   int
	levels                   map[string]int
	lightStage, scorchStacks int
	secondHeavy, extraMark   bool
}

func (c *card) ReduceRecharge(ms int) {
	c.fullyChargedAt = max(0, c.fullyChargedAt-ms)
}

func (c *card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if c.tuning >= 4 && sig.Kind == "precisionDefense" && sig.Slot == ctx.Slot() && sig.Count > 0 && ctx.HasBuff("hanyouyou.scorch") {
		ctx.RestoreEnergy(5 * float64(sig.Count))
	}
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
		responseFrame := [...]int{0, 21, 0, 0, 0}[stage-1]
		return combat.Plan{Name: name, DurationMS: combat.FramesMS(lightFrames[stage-1]), ResourceKey: fmt.Sprintf("light%d", stage), KiboResponseFrame: responseFrame, Apply: func(ctx combat.Context) {
			c.lightStage, c.secondHeavy = stage, false
			ctx.Hit(combat.Hit{Name: name, Ratio: progression.Ratio(lightStageRatio[stage-1], c.levels[string(a)])})
			if c.tuning >= 4 && stage == 5 && ctx.HasBuff("hanyouyou.scorch") {
				// 第五段的球（101003157）与三次爆弹（101003179）各回 5 点。
				ctx.RestoreEnergy(4 * 5)
			}
		}}, nil
	case combat.Heavy:
		second := c.secondHeavy
		key, name, count := "heavy", "鸢回影·重击一段", 4
		frames := heavyFrames
		if second {
			key, name, count = "heavy2", "鸢回影·重击二段", 6
			frames = heavy2Frames
		}
		p := combat.Plan{Name: name, ResourceKey: combat.ManualResource, DurationMS: combat.FramesMS(frames)}
		if c.tuning >= 1 {
			p.During = &combat.Buff{Key: "hanyouyou.poise", Name: "谜图指向·韧性", Target: "self", Poise: 1}
		}
		p.Apply = func(ctx combat.Context) {
			c.lightStage, c.secondHeavy = 0, !second
			ctx.Hit(combat.Hit{Name: name, Ratio: float64(count) * c.ratio("heavy", a)})
			ctx.ApplyResource(key)
			ctx.ApplyResource(key + "Follow")
			if ctx.HasBuff("hanyouyou.fireworks") {
				ctx.Hit(combat.Hit{Name: "焰火·引爆", Ratio: 5 * c.ratio("fireworks", a)})
				ctx.ApplyResource(key + "Ignite")
				if c.tuning >= 1 {
					ctx.Buff(combat.Buff{Key: "hanyouyou.ignite", Name: "谜图指向·火易伤", Target: "enemy", Element: "fire", Vulnerability: .12, DurationMS: 24000})
				}
				c.scorch(ctx, 1)
				// 火伤加成由当前主控继承，切人后立即转给下一位主控。
				ctx.Buff(combat.Buff{Key: "hanyouyou.fire", Name: "来点好玩的！", Target: "active", Element: "fire", Damage: .10, DurationMS: 24000})
			}
			if second && c.extraMark {
				ctx.AddMarks("fire", 1)
				c.extraMark = false
			}
		}
		return p, nil
	case combat.E:
		if ms := ctx.Cooldown("e"); ms > 0 {
			return combat.Plan{}, fmt.Errorf("花照夜冷却还剩 %d ms", ms)
		}
		return combat.Plan{Name: "花照夜", DurationMS: combat.FramesMS(eFrames), KiboResponseFrame: 61, Apply: func(ctx combat.Context) {
			c.lightStage, c.secondHeavy = 0, false
			c.extraMark = true
			ratio := c.ratio("e", a)
			if c.tuning >= 2 {
				ratio *= 1.08
			}
			ctx.Hit(combat.Hit{Name: "花照夜", Ratio: ratio})
			ctx.AddMarks("fire", 1)
			ctx.Buff(combat.Buff{Key: "hanyouyou.fireworks", Name: "焰火", Target: "enemy", DurationMS: 10000})
			if c.tuning >= 4 {
				c.scorch(ctx, 1)
			}
			if c.tuning >= 2 {
				// 10100343 的两次充能顺序恢复，冷却只显示下一次可用时间。
				recharge := combat.SkillCooldown(ctx, 24000)
				c.fullyChargedAt = max(ctx.Now(), c.fullyChargedAt) + recharge
				combat.SetRemainingSkillCooldown(ctx, max(0, c.fullyChargedAt-recharge-ctx.Now()))
			} else {
				ctx.SetCooldown("e", 24000)
			}
		}}, nil
	case combat.Q:
		return combat.Plan{Name: "沐星雨", DurationMS: combat.FramesMS(qFrames), TimeStop: qTimeStop, Apply: func(ctx combat.Context) {
			c.lightStage, c.secondHeavy = 0, false
			// 1 级由六次 40% 和一次 150% 构成，正文为七段合计倍率。
			ratio := c.ratio("q", a)
			if c.tuning >= 4 {
				ratio *= 1.10
			}
			ctx.Hit(combat.Hit{Name: "沐星雨", Ratio: ratio})
			if c.tuning >= 6 && ctx.HasBuff("hanyouyou.fireworks") {
				ctx.Buff(combat.Buff{Key: "hanyouyou.treasure", Name: "宝物登场", Target: "team", Element: "fire", Damage: .16, DurationMS: 24000})
			}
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
