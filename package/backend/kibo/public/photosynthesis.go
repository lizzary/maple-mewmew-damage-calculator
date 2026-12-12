package public

import "maple/combat"

// Photosynthesis is scoped to an uninterrupted stay on the field. Leaving
// invalidates the pending tick even when the owner immediately returns.
type Photosynthesis struct{ entry int }

func (c *Photosynthesis) OnEvent(ctx combat.Context, sig combat.Signal, key string) {
	if sig.Kind == "switch" && sig.Slot != ctx.Slot() {
		c.entry++
		ctx.RemoveBuff(key)
		return
	}
	if sig.Slot != ctx.Slot() || (sig.Kind != "battleStart" && sig.Kind != "enterField") {
		return
	}
	c.entry++
	c.grow(ctx, key, c.entry, 1)
}

func (c *Photosynthesis) grow(ctx combat.Context, key string, entry, tick int) {
	ctx.After(GrowthTickMS, func(ctx combat.Context) {
		if entry != c.entry || !ctx.Active() {
			return
		}
		bonus := min(GrowthCapPercent, float64(tick)*GrowthPerTickPercent) / 100
		ctx.Buff(combat.Buff{Key: key, Name: "光合叶片", Target: "self", KiboOnly: true, Attack: bonus, Defense: bonus})
		if tick < GrowthCapPercent/GrowthPerTickPercent {
			c.grow(ctx, key, entry, tick+1)
		}
	})
}
