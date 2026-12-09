// The sample team is the backend's phase 3 acceptance rotation (TestPhaseThreeKiboRotation):
// 90 级涂山小玉、枫糖、莉莉 against a level 90 dummy; it deals 115,355.62 in 11 seconds.
import { emptyTeam } from './team.js';
import { makeInput } from './sequence.js';

const member = (id, spirit, kibo) => ({
  id,
  level: 90,
  ascension: 0,
  spirit: { id: spirit, level: 90 },
  kibo: { id: kibo, level: 90, sourceLevel: 6, skillLevel: null },
  items: { weapon: null, upper: null, lower: null, earring: null, ring: null },
});

export function sampleTeam() {
  const team = emptyTeam();
  team.slots = [member('xiaoyu', 'flowerdance', 'sencailingdie'), member('maple', 'futurestar', 'tuotuolong'), member('lily', 'farmingtime', 'yinbawa')];
  team.target = { level: 90, hpMode: 'finite', toughnessMode: 'finite' };
  return team;
}

export function sampleSequence() {
  const inputs = [
    ['switch', 1], ['heavy'], ['kibo'], ['e'], ['e'], ['q'],
    ['switch', 2], ['kibo'], ['e'], ['q'],
    ['switch', 0], ['kibo'], ['q'], ['e'], ['light'], ['light'], ['light'],
  ].map(([action, position]) => makeInput(action, position));
  return { items: inputs, caret: inputs.length };
}
