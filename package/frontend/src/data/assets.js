import { SPIRIT_ICONS } from './spiritIcons.js';
import { ITEM_ICONS } from './itemIcons.js';

const portraits = `${import.meta.env.BASE_URL}portraits`;

const HERO = {
  xiaoyu: 101010, maple: 199008, lily: 102001, pepe: 101008, lanxiangzi: 101014, ruby: 103002,
  misha: 107002, abi: 107003, luluka: 108002, moyin: 109001, xiaer: 109002, falanta: 111001,
  jisebeilu: 112001, hanyouyou: 101003, pengpeng: 101007, xifuliya: 107001, teilala: 108001,
  midi: 108003, katalu: 108005, ainisi: 112002, xinglinzhe: 199001, nuonuo: 199003,
};

const PET = {
  tiezongbazhu: 500231, yanzongbazhu: 500814, jiaodouxi: 500042, leiguanmao: 500082, sencailingdie: 500185,
  qieyingzhiyi: 500360, keruixia: 500537, amaerdiya: 500364, menghuajiuwei: 500611, fengyishijiu: 500056,
  kukuerke: 500306, biyulinglong: 500026, liaoyanchilong: 500766, xingyunyio: 500220, rongxinbulini: 500313,
  sirong: 500755, sanjiaoxi: 500041, luoyilai: 500309, tingyushou: 500168, dianjutang: 500070,
  suibingtu: 500081, liyahu: 500256, senfufu: 500518, lierankuangsha: 500295, heibaiwuan: 500558,
  luoxingmao: 500118, liuguangjinmiexingmiao: 500753, zuanshanxi: 500053, mokongqiu: 500371,
  yinbawa: 500370, jingjingying: 500367, tuotuolong: 500206,
};

export const characterPortrait = (id) => (Object.hasOwn(HERO, id) ? `${portraits}/characters/${HERO[id]}.webp` : null);
export const kiboPortrait = (id) => (Object.hasOwn(PET, id) ? `${portraits}/kibo/${PET[id]}.png` : null);
// Spirit icons are a tilted card on a transparent square; the interface crops to the art.
export const spiritPortrait = (id) => (Object.hasOwn(SPIRIT_ICONS, id) ? `${portraits}/spirits/${SPIRIT_ICONS[id]}.webp` : null);
// Equipment IDs are the game's own numbers, so an icon is saved under the ID itself.
export const itemPortrait = (id) => (ITEM_ICONS.has(id) ? `${portraits}/items/${id}.webp` : null);
