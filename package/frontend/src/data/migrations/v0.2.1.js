// v0.2.1 lets the training dummy take any level from 1 to 100 and its own HP, defense and
// toughness (`target.custom`, present only while one is set). A team saved before has its
// dummy on a ten-level tier with the stats of that level, which loads as it is.
export function migrate({ team, sequence }) {
  return { team, sequence };
}
