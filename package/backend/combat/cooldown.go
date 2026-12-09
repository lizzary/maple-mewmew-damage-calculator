package combat

// SkillCooldown applies the owner's gear to a new E cooldown or recharge.
// Existing remaining times are already adjusted.
func SkillCooldown(ctx Context, ms int) int {
	if owner, ok := ctx.(interface{ SkillCooldownMS(int) int }); ok {
		return owner.SkillCooldownMS(ms)
	}
	return ms
}

// SetRemainingSkillCooldown updates already-reduced time (charges or fixed refunds).
func SetRemainingSkillCooldown(ctx Context, ms int) {
	if owner, ok := ctx.(interface{ SetRemainingSkillCooldown(int) }); ok {
		owner.SetRemainingSkillCooldown(ms)
	} else {
		ctx.SetCooldown("e", ms)
	}
}
