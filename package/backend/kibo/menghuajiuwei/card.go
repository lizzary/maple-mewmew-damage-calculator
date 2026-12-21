package menghuajiuwei

import (
	"math/rand"
	"slices"

	"maple/combat"
	"maple/kibo/factor"
)

const bondsKey = "menghuajiuwei.bonds"

type card struct{ random *rand.Rand }

func newCard(int) combat.Attachment { return &card{} }

func (c *card) Signature(ctx combat.Context, base []combat.KiboHit) (int, []combat.KiboHit) {
	// 起手前已持有缘聚才追加强化火焰，与普通火焰连续计段。
	if ctx.BuffStacks(bondsKey) == maxBonds {
		return combat.FramesMS(enhancedFrames), append(slices.Clone(base), enhancedFlame)
	}
	return 0, base
}

func (c *card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if factor.OwnDamage(ctx, sig) && !sig.Periodic {
		if c.random == nil {
			c.random = combat.NewRand("menghuajiuwei", ctx.Slot())
		}
		if c.random.Float64() < burnChancePercent/100.0 {
			ctx.ApplyPeriodic(combat.PeriodicDamage{
				Key: "kibo.burn", Name: "引火体质·燃烧", Status: combat.DOTTarget,
				Hit:        combat.Hit{Kibo: true, Element: "fire", Ratio: burnPercent / 100.0},
				DurationMS: burnDurationMS, IntervalMS: 1000, MaxStacks: 1,
			})
		}
	}
	if sig.Slot != ctx.Slot() {
		return
	}
	var gain int
	switch sig.Kind {
	case "kibo":
		ctx.AddMarks("fire", 1)
		gain = signatureBonds
	case combat.KiboSkill, string(combat.JointStrike):
		// 结缘（520174001）只匹配普通技能和合击。特技自带三层。
		gain = 1
	default:
		return
	}
	// 520174004 在每个接收者身上共享九层。520174003 的满层加成只生效一份。
	bonus := combat.ScalePercent(baseFirePercent, firePer100, extraFireCapPercent, ctx.KiboBaseStats().Overlimit/100)
	ctx.Buff(combat.Buff{Key: bondsKey, Name: "缘聚", Target: "team", Element: "fire", Unique: true,
		Stacks: gain, MaxStacks: maxBonds, Damage: bonus, DurationMS: bondDurationMS})
	if ctx.BuffStacks(bondsKey) == maxBonds {
		ctx.Buff(combat.Buff{Key: "menghuajiuwei.full", Name: "缘结成", Target: "team", Element: "fire", Unique: true,
			Damage: fullBondsBonusPercent / 100.0, DurationMS: bondDurationMS})
	}
}
