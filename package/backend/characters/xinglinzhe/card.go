package xinglinzhe

import (
	"fmt"
	"math/rand/v2"

	"maple/characters/progression"
	"maple/combat"
)

type card struct {
	tuning      int
	levels      map[string]int
	stage       int
	thrustReady bool
	random      *rand.Rand
}

func (c *card) ratio(key string, origin combat.Action) float64 {
	return skills[key][max(1, c.levels[string(origin)])-1] / 100
}

// 满层时在其余未满属性中等概率抽取，每次模拟使用同一初始种子以便复算。
func (c *card) copyMark(ctx combat.Context) {
	last := ctx.LastMark()
	if last == "" {
		return
	}
	if ctx.Marks(last) < 5 {
		ctx.AddMarks(last, 1)
		return
	}
	var available []string
	for _, el := range [...]string{"fire", "water", "ice", "wind", "wood", "earth", "thunder", "light", "dark"} {
		if ctx.Marks(el) < 5 {
			available = append(available, el)
		}
	}
	if len(available) > 0 {
		ctx.AddMarks(available[c.random.IntN(len(available))], 1)
	}
}

func (c *card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if c.tuning >= 2 && sig.Kind == "battleStart" {
		ctx.After(5000, recoverEnergy)
	}
}

func recoverEnergy(ctx combat.Context) {
	ctx.RestoreEnergy(2)
	ctx.After(5000, recoverEnergy)
}

func (c *card) radiance(ctx combat.Context) {
	if c.tuning >= 1 {
		// 199001262：派生重击和 E 均为九次接触，后续突刺不算在内。
		ctx.RestoreEnergy(9)
	}
	penetration := .10
	if c.tuning >= 4 {
		penetration = .15
	}
	ctx.Buff(combat.Buff{Key: "xinglinzhe.radiance", Name: "辉映", Target: "team", DefensePenetration: penetration, DurationMS: effectDuration})
}

// 199001272 复用 199001266，每个槽位独立刷新，E 不覆盖队友的剩余时间。
func moment(ctx combat.Context, slot int) {
	ctx.Buff(combat.Buff{Key: "xinglinzhe.moment", Name: "星临时刻", Target: "team", TargetSlot: slot, ElementalDamage: .15, DurationMS: effectDuration})
}

func (c *card) Plan(ctx combat.Context, a combat.Action) (combat.Plan, error) {
	switch a {
	case combat.Light:
		if c.thrustReady {
			// 两种起手都跳转到 19900101 子技能 1。199001075 归普攻，使用普攻等级。
			return combat.Plan{Name: "跃动之星·突刺", ResourceKey: "thrust", DurationMS: combat.FramesMS(thrustFrames), KiboResponseFrame: combat.Missing, Apply: func(ctx combat.Context) {
				c.thrustReady, c.stage = false, 2
				ctx.Hit(combat.Hit{Name: "跃动之星·突刺", Ratio: c.ratio("thrust", combat.Light)})
			}}, nil
		}
		stage := c.stage%lightStages + 1
		name := fmt.Sprintf("跃动之星·轻击%d", stage)
		responseFrame := [...]int{9, 8, 15, 9, 8}[stage-1]
		return combat.Plan{Name: name, ResourceKey: fmt.Sprintf("light%d", stage), DurationMS: combat.FramesMS(lightFrames[stage-1]), KiboResponseFrame: responseFrame, Apply: func(ctx combat.Context) {
			c.stage = stage
			ctx.Hit(combat.Hit{Name: name, Ratio: progression.Ratio(lightParts[stage-1], c.levels["light"])})
		}}, nil
	case combat.Heavy:
		frames := heavyFrames
		key, name := "heavy", "跃动之星·重击"
		if c.stage >= 4 {
			frames = derivedHeavyFrames
			key, name = "derivedHeavy", "跃动之星·派生重击"
		}
		return combat.Plan{Name: name, ResourceKey: key, DurationMS: combat.FramesMS(frames), Apply: func(ctx combat.Context) {
			c.stage, c.thrustReady = 0, false
			ctx.Hit(combat.Hit{Name: name, Ratio: c.ratio(key, a)})
			if key == "derivedHeavy" {
				c.radiance(ctx)
				c.thrustReady = true
			}
		}}, nil
	case combat.E:
		if left := ctx.Cooldown("e"); left > 0 {
			return combat.Plan{}, fmt.Errorf("明耀之光冷却还剩 %d ms", left)
		}
		return combat.Plan{Name: "明耀之光", DurationMS: combat.FramesMS(eFrames), Apply: func(ctx combat.Context) {
			c.stage, c.thrustReady = 0, true
			ctx.Hit(combat.Hit{Name: "明耀之光", Ratio: c.ratio("e", a)})
			c.copyMark(ctx)
			c.radiance(ctx)
			if c.tuning >= 2 {
				moment(ctx, ctx.Slot())
			}
			resonance := .10
			if c.tuning >= 4 {
				resonance = .20
			}
			ctx.Buff(combat.Buff{Key: "xinglinzhe.resonance", Name: "星之鸣响", Target: "enemy", ElementalDamage: resonance, DurationMS: effectDuration})
			ctx.SetCooldown("e", 24000)
		}}, nil
	case combat.Q:
		return combat.Plan{Name: "终将归于星海", DurationMS: combat.FramesMS(qFrames), TimeStop: qTimeStop, Apply: func(ctx combat.Context) {
			c.stage, c.thrustReady = 0, false
			multiplier := 1.0
			if c.tuning >= 1 {
				multiplier += .10
			}
			if c.tuning >= 6 {
				multiplier += .15
			}
			ctx.Hit(combat.Hit{Name: "终将归于星海", Ratio: c.ratio("q", a) * multiplier})
			if c.tuning >= 6 {
				ctx.RestoreEnergy(5)
				for slot := 1; slot <= ctx.TeamSize(); slot++ {
					moment(ctx, slot)
				}
			}
			c.copyMark(ctx)
		}}, nil
	case combat.Exit:
		p := combat.Plan{Apply: func(combat.Context) { c.stage, c.thrustReady = 0, false }}
		if ctx.Cooldown("exit") == 0 {
			p = combat.Plan{Name: "星辉之环", Apply: func(ctx combat.Context) {
				c.stage, c.thrustReady = 0, false
				c.copyMark(ctx)
				ctx.Buff(combat.Buff{Key: "xinglinzhe.ring", Name: "星辉之环", Target: "team", Attack: c.ratio("exit", a), DurationMS: effectDuration})
				ctx.SetCooldown("exit", 24000)
			}}
		}
		return p, nil
	case combat.Entry, combat.Kibo:
		return combat.Plan{}, nil
	default:
		return combat.Plan{}, fmt.Errorf("星临者不支持动作 %q", a)
	}
}
