import { SPIRIT_ICONS } from './spiritIcons.js';
import { ITEM_ICONS } from './itemIcons.js';
import { HERO, PET } from './gameIds.js';

const portraits = `${import.meta.env.BASE_URL}portraits`;

export const characterPortrait = (id) => (Object.hasOwn(HERO, id) ? `${portraits}/characters/${HERO[id]}.webp` : null);
export const kiboPortrait = (id) => (Object.hasOwn(PET, id) ? `${portraits}/kibo/${PET[id]}.png` : null);
// SpiritPortrait crops both square cards and landscape illustrations to the artwork.
export const spiritPortrait = (id) => (Object.hasOwn(SPIRIT_ICONS, id) ? `${portraits}/spirits/${SPIRIT_ICONS[id]}.webp` : null);
// Equipment IDs are the game's own numbers, so an icon is saved under the ID itself.
export const itemPortrait = (id) => (ITEM_ICONS.has(id) ? `${portraits}/items/${id}.webp` : null);
