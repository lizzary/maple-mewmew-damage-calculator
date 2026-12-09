// Craftsmanship tiers drawn as colours on gear sockets (presentation only).
export const QUALITY_COLOR = {
  新手: { fill: '#eef0ea', ink: '#6f7a66' },
  进阶: { fill: '#e3f1e4', ink: '#3f8a4f' },
  精良: { fill: '#e2ecfa', ink: '#3f69b5' },
  史诗: { fill: '#efe5f8', ink: '#7a4fb0' },
  传奇: { fill: '#fbefd4', ink: '#a86a12' },
};

// Weapon rarity. Tiles take the gold and purple of the spirit cards' frames;
// text tags use the same tones as the rarity chips elsewhere (maple, berry).
export const RARITY_TONE = {
  金色: { fill: '#fbefd4', ink: '#a86a12', tagFill: 'var(--maple-100)', tagInk: 'var(--maple-700)' },
  紫色: { fill: 'var(--el-thunder-soft)', ink: 'var(--el-thunder-ink)', tagFill: 'var(--berry-100)', tagInk: 'var(--berry-700)' },
};

export const ROMAN = ['', 'I', 'II', 'III', 'IV', 'V', 'VI'];
