package maple

import (
	"fmt"

	"maple/characters/progression"
	"maple/combat"
)

const comboKey = "maple.combo"

type card struct {
	tuning          int
	skillLevels     map[string]int
	lightStage      int
	secondSpinUntil int
	passiveUntil    int
	passiveStacks   int
	nextExplosion   int
	spinStacks      int
}

func (c *card) ratio(table string, action combat.Action) float64 {
	level := max(1, c.skillLevels[string(action)])
	return skills[table][level-1] / 100
}

func (c *card) grantCombo(ctx combat.Context) {
	b := combat.Buff{Key: comboKey, Name: "喵喵连击", Target: "self", DurationMS: comboDuration}
	if c.tuning >= 1 {
		b.Target, b.DurationMS = "active", 24000
	}
	if c.tuning >= 2 {
		// 199008405 使用公式 123，按枫糖局外面板取值，不递归计入连击自身。
		b.AttackFlat = ctx.BaseAttack() * .08
	}
	ctx.Buff(b)
}

func (c *card) hit(ctx combat.Context, name string, ratio float64) {
	ctx.Hit(combat.Hit{Name: name, Ratio: ratio})
	// 零弦连击跟随枫糖，离场后的法阵仍可触发。一弦起改由主控命中触发。
	if c.tuning == 0 && ctx.HasBuff(comboKey) {
		ctx.Hit(combat.Hit{Name: "喵喵连击", True: true, Ratio: trueRatio})
	}
}

func (c *card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if c.tuning < 1 || sig.Kind != "hit" || sig.Kibo || sig.Overlimit || sig.True {
		return
	}
	lead := ctx.ActiveMember()
	if sig.Slot != lead.Slot() || !lead.HasBuff(comboKey) {
		return
	}
	lead.Hit(combat.Hit{Name: "喵喵连击", True: true, Ratio: trueRatio * 1.5})
	if c.tuning >= 2 && ctx.Now() >= c.nextExplosion {
		c.nextExplosion = ctx.Now() + 10000
		// 199008412 虽有 12% 的原始削韧字段，但 damageType=6。真伤不走对敌常规削韧。
		for range 4 {
			ctx.Hit(combat.Hit{Name: "喵喵连击·爆炸", True: true, Ratio: .625})
		}
	}
}

func (c *card) boostSpin(ctx combat.Context) {
	if c.tuning < 6 {
		return
	}
	if !ctx.HasBuff("maple.spin.strength") {
		c.spinStacks = 0
	}
	c.spinStacks = min(2, c.spinStacks+1)
	ctx.Buff(combat.Buff{Key: "maple.spin.strength", Name: "握紧！星星的连结", Target: "team", Overlimit: .06 * float64(c.spinStacks), DurationMS: 20000})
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
		stage := c.lightStage%len(lightBase) + 1
		name := fmt.Sprintf("星喵舞步·轻击%d", stage)
		responseFrame := [...]int{3, 3, 0, 3}[stage-1]
		return combat.Plan{Name: name, ResourceKey: fmt.Sprintf("light%d", stage), DurationMS: combat.FramesMS(lightFrames[stage-1]), KiboResponseFrame: responseFrame, Apply: func(ctx combat.Context) {
			c.lightStage = stage
			c.hit(ctx, name, progression.Ratio(lightBase[stage-1], c.skillLevels["light"]))
		}}, nil
	case combat.Heavy:
		return combat.Plan{Name: "星喵舞步·重击", ResourceKey: combat.ManualResource, DurationMS: combat.FramesMS(heavyFrames), Apply: func(ctx combat.Context) {
			c.lightStage = 0
			c.grantCombo(ctx)
			// 满额重击按五次接触结算，Lv.1 总倍率 30%，单次接触 6%。
			for i := 0; i < heavyHits; i++ {
				c.hit(ctx, "星喵舞步·重击", c.ratio("heavy", action)/heavyHits)
				ctx.ApplyResource("heavyHit")
			}
		}}, nil
	case combat.E:
		return c.spin(ctx)
	case combat.Q:
		hadCombo := ctx.HasBuff(comboKey)
		return combat.Plan{Name: "肉垫冲击", DurationMS: combat.FramesMS(qFrames), TimeStop: qTimeStop, Apply: func(ctx combat.Context) {
			c.lightStage = 0
			c.hit(ctx, "肉垫冲击", c.ratio("q", action))
			ctx.AddMarks("light", 2)
			ctx.AddMarks("wood", 1)
			if hadCombo {
				c.grantPassive(ctx)
			}
			c.grantCombo(ctx)
			ctx.Buff(combat.Buff{Key: "maple.field", Name: "肉垫冲击·法阵", Target: "active", Overlimit: fieldBoost, DurationMS: fieldSeconds * 1000, LingerMS: fieldLinger})
			for second := 1; second <= fieldSeconds; second++ {
				ctx.After(second*1000, func(ctx combat.Context) {
					c.hit(ctx, "肉垫冲击·法阵", c.ratio("qField", action))
					ctx.ApplyResource("qField")
				})
			}
		}}, nil
	case combat.Exit:
		// 即使离场技能冷却，切人仍中断枫糖的普通攻击连段。
		if ctx.Cooldown("exit") > 0 {
			return combat.Plan{Apply: func(combat.Context) { c.lightStage = 0 }}, nil
		}
		return combat.Plan{Name: "元气鼓舞", Apply: func(ctx combat.Context) {
			c.lightStage = 0
			c.hit(ctx, "元气鼓舞", c.ratio("exit", action))
			if c.tuning >= 4 {
				ctx.Buff(combat.Buff{Key: "maple.exposed", Name: "喵呜！尾尖的旋律", Target: "enemy", Element: "light", Vulnerability: .08, DurationMS: 24000})
			}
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
		return combat.Plan{Name: "闪亮旋风·第二段", ResourceKey: combat.ManualResource, DurationMS: combat.FramesMS(secondSpinFrames), KiboResponseFrame: combat.Missing, Apply: func(ctx combat.Context) {
			c.lightStage = 0
			c.secondSpinUntil = 0
			// 原生动作有七次命中，每次都可以触发一次喵喵连击。
			for i := 0; i < spinHits; i++ {
				c.hit(ctx, "闪亮旋风·第二段", c.ratio("e", combat.E)/spinHits)
				ctx.ApplyResource("spinHit")
			}
			c.boostSpin(ctx)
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
	return combat.Plan{Name: "闪亮旋风", DurationMS: combat.FramesMS(eFrames), Apply: func(ctx combat.Context) {
		c.lightStage = 0
		ctx.SetCooldown("e", skillCooldown)
		c.boostSpin(ctx)
		ctx.Buff(combat.Buff{Key: "maple.spin.attack", Name: "闪亮旋风·攻击提升", Target: "team", Attack: spinBoost, DurationMS: boostDuration})
		ctx.AddMarks("light", 1)
		if hadCombo {
			c.secondSpinUntil = ctx.Now() + spinWindow
			c.grantPassive(ctx)
		}
	}}, nil
}
