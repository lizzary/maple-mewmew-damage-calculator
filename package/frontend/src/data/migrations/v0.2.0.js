// v0.1.1 (c2353b95) had ranks, but no tuning, spirit stars or kibo factors.
// Unversioned development builds may already have some of these choices.
export function migrate({ team, sequence }, catalog) {
  const slots = team.slots.map((member) => {
    if (member === null) return null;
    const { spirit, kibo } = member;
    return {
      tuning: 0,
      ...member,
      spirit: spirit === null ? null : { stars: 1, ...spirit },
      kibo: kibo === null ? null : { initial: catalog.kiboById[kibo.id].initialCandidates[0] ?? null, flash: null, ...kibo },
    };
  });
  return { team: { ...team, slots }, sequence };
}
