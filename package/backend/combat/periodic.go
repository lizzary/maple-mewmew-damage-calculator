package combat

// PeriodicDamage describes a single target status. Shared assets use the
// same key across species, even when their displayed skill names differ.
type PeriodicDamage struct {
	Key, Name                 string
	Status                    TargetCondition
	Hit                       Hit
	DurationMS, IntervalMS    int
	MaxStacks, StacksPerApply int     // zero defaults to one
	BlockReapply              bool    // 14004 rejects new applications until expiry
	FinalRatio                float64 // additional hit after the last tick
}
