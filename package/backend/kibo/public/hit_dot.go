package public

import (
	"math/rand"

	"maple/combat"
	"maple/kibo/factor"
)

// HitDOT tracks the target condition, not the kibo's unmodelled damage ticks.
// Each equipped card has a reproducible roll sequence, independent of other slots.
type HitDOT struct {
	Key, Name  string
	Element    string
	DurationMS int
	Chance     float64
	OnCrit     bool
	Seed       int64
	random     *rand.Rand
}

func (p *HitDOT) OnEvent(ctx combat.Context, sig combat.Signal) {
	if !factor.OwnDamage(ctx, sig) || (p.Element != "" && sig.Element != p.Element) {
		return
	}
	chance := p.Chance
	if p.OnCrit {
		chance = sig.CritChance
	}
	if chance <= 0 {
		return
	}
	if p.random == nil {
		p.random = rand.New(rand.NewSource(p.Seed + int64(ctx.Slot())))
	}
	if p.random.Float64() < chance {
		ctx.Buff(combat.Buff{Key: p.Key, Name: p.Name, Target: "enemy", Status: combat.DOTTarget, DurationMS: p.DurationMS})
	}
}
