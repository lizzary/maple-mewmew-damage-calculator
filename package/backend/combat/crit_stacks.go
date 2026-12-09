package combat

// CritStacks tracks the distribution of stacks for crit-triggered effects.
// Each successful crit refreshes the expiry of all stacks in that outcome.
type CritStacks struct{ active []critBucket }

type critBucket struct {
	expires int
	prob    []float64 // index i is the probability of i+1 stacks
}

func (c *CritStacks) Add(ctx Context, chance float64, limit, ms int, publish func(Context, float64)) {
	next := critBucket{ctx.Now() + ms, make([]float64, limit)}
	zero := 1.0
	for i := range c.active {
		for stacks, probability := range c.active[i].prob {
			zero -= probability
			next.prob[min(limit-1, stacks+1)] += chance * probability
			c.active[i].prob[stacks] *= 1 - chance
		}
	}
	next.prob[0] += max(0, zero) * chance
	if n := len(c.active); n > 0 && c.active[n-1].expires == next.expires {
		for i, probability := range next.prob {
			c.active[n-1].prob[i] += probability
		}
	} else {
		c.active = append(c.active, next)
		ctx.AtExpiry(ms, func(ctx Context) {
			c.active = c.active[1:]
			publish(ctx, c.expected())
		})
	}
	publish(ctx, c.expected())
}

func (c *CritStacks) expected() float64 {
	var stacks float64
	for _, b := range c.active {
		for i, p := range b.prob {
			stacks += float64(i+1) * p
		}
	}
	return stacks
}
