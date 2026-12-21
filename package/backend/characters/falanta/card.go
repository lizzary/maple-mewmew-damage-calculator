package falanta

import (
	"fmt"
	"maple/combat"
)

type card struct {
	tuning                 int
	skillLevels            map[string]int
	lightStage             int
	chaseStage             int
	chaseFromE             bool
	chaseUntil             int
	wingStacks             int
	guaranteed, nextShield int
	nextWind, nextThunder  int
}

func (c *card) ratio(table string, skill combat.Action) float64 {
	return skills[table][max(1, c.skillLevels[string(skill)])-1] / 100
}

// 自动选风印记优先；需要两枚时必须同属性且足量。
func markType(ctx combat.Context, count int) string {
	for _, el := range []string{"wind", "thunder"} {
		if ctx.Marks(el) >= count {
			return el
		}
	}
	return ""
}

// 分支跟随命中时可实际消耗的印记；施放途中队友也可能提供印记。
func spend(ctx combat.Context, key string, count int) bool {
	el := markType(ctx, count)
	if el == "" {
		ctx.ApplyResource(key)
		return false
	}
	spent := ctx.ConsumeMarks(el, count)
	ctx.ApplyResource(key + "Break")
	ctx.BurstOnce(el, spent)
	ctx.Pursuit(spent)
	return true
}

func (c *card) wings(ctx combat.Context) {
	if !ctx.HasBuff("falanta.wings") {
		c.wingStacks = 0
	}
	c.wingStacks = min(6, c.wingStacks+1)
	ctx.Buff(combat.Buff{Key: "falanta.wings", Name: "扬翼", Target: "active", CritDamage: 0.08 * float64(c.wingStacks), DurationMS: 24000})
}

func (c *card) openChase(ctx combat.Context, origin combat.Action) {
	c.chaseStage = 1
	c.chaseFromE = origin == combat.E
	c.chaseUntil = ctx.Now() + 2000
}

func (c *card) guarantee(ctx combat.Context) {
	if c.tuning >= 1 {
		c.guaranteed = 6
		ctx.Buff(combat.Buff{Key: "falanta.guarantee", Name: "风起，羽翼展开", Target: "self", DurationMS: 20000})
	}
}

func (c *card) chaseResource(ctx combat.Context, key string, stage int) {
	// 111001501 在追击二段第四击检查印记；504 在三段首击检查。
	// 336→337 的引爆标记还决定三段随后三击使用哪条轨道。
	if stage == 3 {
		if spend(ctx, key, 1) {
			key += "Break"
		}
	} else {
		ctx.ApplyResource(key)
	}
	// 111001560→561→562→563，首击命中后获得护盾，再加成余下的命中。
	if c.tuning >= 2 && ctx.Now() >= c.nextShield {
		c.nextShield = ctx.Now() + 10000
		ctx.Buff(combat.Buff{Key: "falanta.shield", Name: "孤鹰穿越峡谷", Target: "self", Shield: .10 * ctx.MaxHP(), BreakEfficiency: .20})
	}
	switch stage {
	case 1:
		ctx.ApplyResource("chase1Tail")
	case 2:
		ctx.ApplyResource(key)
		ctx.ApplyResource(key)
		spend(ctx, key, 1)
		ctx.ApplyResource("chase2Tail")
	case 3:
		ctx.ApplyResource(key + "Tail")
	}
}

func (c *card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if c.tuning < 6 || sig.Kind != "hit" || sig.Slot != ctx.Slot() || sig.Kibo || !sig.Overlimit {
		return
	}
	// 111001569/570：风、雷分别维护五个独立到期的效果；满层时只替换最早的一层。
	var next *int
	switch sig.Element {
	case "wind":
		next = &c.nextWind
	case "thunder":
		next = &c.nextThunder
	default:
		return
	}
	key := fmt.Sprintf("falanta.resolve.%s.%d", sig.Element, *next)
	*next = (*next + 1) % 5
	ctx.Buff(combat.Buff{Key: key, Name: "霍克加尔的决心", Target: "enemy", Element: sig.Element, Vulnerability: .04, DurationMS: 20000})
}

func (c *card) Plan(ctx combat.Context, action combat.Action) (combat.Plan, error) {
	switch action {
	case combat.Light:
		// 本项目没有按键帧输入，连续轻击视作满足追击时机，E 窗口采用文案的 2 秒。
		guaranteed := c.guaranteed > 0 && ctx.HasBuff("falanta.guarantee")
		if guaranteed || c.chaseStage != 0 && ctx.Now() < c.chaseUntil {
			stage := max(1, c.chaseStage)
			key := fmt.Sprintf("chase%d", stage)
			name := fmt.Sprintf("疾风投羽·追击%d", stage)
			frames := chaseFrames[stage-1]
			if c.chaseFromE {
				frames = eChaseFrames[stage-1]
			} else if guaranteed {
				frames = guaranteedChaseFrames[stage-1]
			}
			responseFrame := [...]int{0, combat.Missing, combat.Missing}[stage-1]
			return combat.Plan{Name: name, ResourceKey: combat.ManualResource, DurationMS: combat.FramesMS(frames), KiboResponseFrame: responseFrame, Apply: func(ctx combat.Context) {
				c.wings(ctx)
				ratio := c.ratio(key, action)
				if c.tuning >= 1 {
					ratio *= 1.20
				}
				ctx.Hit(combat.Hit{Name: name, Ratio: ratio})
				c.chaseResource(ctx, key, stage)
				if stage == 3 {
					c.chaseStage, c.chaseFromE = 0, false
					// 111001554 只在追击第三段扣除一层，非每一击都扣。
					if guaranteed {
						c.guaranteed--
						if c.guaranteed == 0 {
							ctx.RemoveBuff("falanta.guarantee")
						}
					}
				} else {
					c.chaseStage = stage + 1
					if guaranteed {
						c.chaseUntil = ctx.Now() + 2000
					}
				}
			}}, nil
		}
		stage := c.lightStage%len(lightFrames) + 1
		key := fmt.Sprintf("light%d", stage)
		name := fmt.Sprintf("疾风投羽·轻击%d", stage)
		responseFrame := [...]int{0, 12, 0, 0}[stage-1]
		return combat.Plan{Name: name, ResourceKey: key, DurationMS: combat.FramesMS(lightFrames[stage-1]), KiboResponseFrame: responseFrame, Apply: func(ctx combat.Context) {
			c.lightStage = stage
			ctx.Hit(combat.Hit{Name: name, Ratio: c.ratio("light", action) * lightStageRatio[stage-1] / 263})
			c.openChase(ctx, action)
		}}, nil
	case combat.Heavy:
		return combat.Plan{Name: "疾风投羽·重击", DurationMS: combat.FramesMS(heavyFrames), Apply: func(ctx combat.Context) {
			c.lightStage, c.chaseStage, c.chaseFromE = 0, 0, false
			ctx.Hit(combat.Hit{Name: "疾风投羽·重击", Ratio: c.ratio("heavy", action)})
		}}, nil
	case combat.E:
		if left := ctx.Cooldown("e"); left > 0 {
			return combat.Plan{}, fmt.Errorf("斩彻裂空冷却还剩 %d ms", left)
		}
		return combat.Plan{Name: "斩彻裂空", DurationMS: combat.FramesMS(eFrames), KiboResponseFrame: 11, Apply: func(ctx combat.Context) {
			c.lightStage = 0
			ctx.Hit(combat.Hit{Name: "斩彻裂空", Ratio: c.ratio("e", action)})
			ctx.AddMarks("wind", 2)
			c.openChase(ctx, action)
			c.guarantee(ctx)
			ctx.Buff(combat.Buff{Key: "falanta.brand", Name: "烙印", Target: "enemy", BrokenVulnerability: 0.15, DurationMS: 15000})
			ctx.SetCooldown("e", 18000)
		}}, nil
	case combat.Q:
		return combat.Plan{Name: "风暴再临", ResourceKey: combat.ManualResource, DurationMS: combat.FramesMS(qFrames), TimeStop: qTimeStop, Apply: func(ctx combat.Context) {
			c.lightStage, c.chaseStage, c.chaseFromE = 0, 0, false
			ctx.Hit(combat.Hit{Name: "风暴再临", Ratio: c.ratio("q", action)})
			if c.tuning >= 4 {
				ctx.Buff(combat.Buff{Key: "falanta.blade", Name: "锋刃被风雕琢", Target: "enemy", Vulnerability: .15, DurationMS: 24000})
			}
			// 17199180309990001 第 211 帧启动 517，212 帧 332 消印引爆
			// 后注入 577；第 221、228、235 帧的 312 已有破坏效率加成。
			ctx.ApplyResource("q")
			if spend(ctx, "qFifth", 2) {
				ctx.Buff(combat.Buff{Key: "falanta.break", Name: "风暴再临·架势破坏效率", Target: "self", DurationMS: 15000, BreakEfficiency: c.ratio("qBreakEfficiency", action)})
			}
			ctx.ApplyResource("qTail")
			c.guarantee(ctx)
		}}, nil
	case combat.Entry:
		if ctx.Cooldown("entry") > 0 {
			return combat.Plan{}, nil
		}
		return combat.Plan{Name: "追猎之翼", DurationMS: combat.FramesMS(entryFrames), TimeStop: entryTimeStop, Apply: func(ctx combat.Context) {
			c.lightStage = 0
			c.wings(ctx)
			ctx.Hit(combat.Hit{Name: "追猎之翼", Ratio: c.ratio("entry", action)})
			ctx.ApplyResource("entryArrow")
			c.openChase(ctx, action)
			ctx.SetCooldown("entry", 24000)
		}}, nil
	case combat.Exit:
		return combat.Plan{Apply: func(combat.Context) { c.lightStage, c.chaseStage, c.chaseFromE = 0, 0, false }}, nil
	case combat.Kibo:
		return combat.Plan{}, nil
	default:
		return combat.Plan{}, fmt.Errorf("法兰塔不支持动作 %q", action)
	}
}
