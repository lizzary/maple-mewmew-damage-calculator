import { useState } from 'react';
import styles from './Portrait.module.css';

/**
 * A character, kibo, spirit or equipment portrait on a tinted tile. Falls back to the first
 * character of the name when the image is unavailable. `tint`/`ink` override
 * the element colours, `edge` draws a hairline over the image, and `zoom` with
 * `focus` crops into the picture.
 */
export function Portrait({ src, name = '', element = 'none', size = 48, shape = 'square', className = '', ring, tint, ink, edge, zoom, focus }) {
  const [state, setState] = useState(src ? 'loading' : 'failed');
  // Start over when the same slot shows a different picture.
  const [shown, setShown] = useState(src);
  if (shown !== src) {
    setShown(src);
    setState(src ? 'loading' : 'failed');
  }
  const style = {
    '--size': `${size}px`,
    '--tint': tint ?? `var(--el-${element}-soft)`,
    '--ink': ink ?? `var(--el-${element}-ink)`,
    '--ring': ring ?? 'transparent',
  };
  if (edge) style['--edge'] = edge;
  if (zoom) style['--zoom'] = zoom;
  if (focus) style['--focus'] = focus;
  return (
    <span className={`${styles.frame} ${styles[shape]} ${edge ? styles.edged : ''} ${className}`} style={style}>
      {state !== 'failed' && (
        <img
          className={`${styles.image} ${state === 'loaded' ? styles.loaded : ''}`}
          src={src}
          alt=""
          loading="lazy"
          decoding="async"
          draggable={false}
          onLoad={() => setState('loaded')}
          onError={() => setState('failed')}
        />
      )}
      {state !== 'loaded' && <span className={styles.monogram}>{[...name][0] ?? ''}</span>}
    </span>
  );
}

// Gold and purple spirits keep their rarity colour around the cropped artwork;
// equipment of the same rarity sits on the same tint.
const SPIRIT_TONE = {
  金色: { tint: '#fbefd4', ink: '#a86a12', edge: 'rgb(217 162 58 / 0.7)' },
  紫色: { tint: 'var(--el-thunder-soft)', ink: 'var(--el-thunder-ink)', edge: 'rgb(138 102 211 / 0.55)' },
};

// Landscape illustrations need individual focal points instead of the tilted card's centre.
const SPIRIT_FOCUS = {
  courtyardrain: '63% 5%',
  shadowslayer: '75% 10%',
  wonderbazaar: '80% 8%',
};

/** A spirit's card art, cropped to the picture unless `whole` shows the tilted card itself. */
export function SpiritPortrait({ spirit, size = 36, shape = 'square', whole = false, className = '' }) {
  const tone = SPIRIT_TONE[spirit?.rarity] ?? SPIRIT_TONE.紫色;
  return (
    <Portrait
      src={spirit?.portrait}
      name={spirit?.name}
      size={size}
      shape={shape}
      tint={tone.tint}
      ink={tone.ink}
      edge={whole ? undefined : tone.edge}
      zoom={whole ? undefined : 2.1}
      focus={whole ? undefined : SPIRIT_FOCUS[spirit?.id] ?? '50% 42%'}
      className={className}
    />
  );
}

/**
 * An equipment icon on the tint of its rarity. Equipped pieces pass the colour of
 * their craftsmanship as `tint`/`ink`. Large tiles leave the art a margin; small ones
 * give it the whole tile so the silhouette stays readable.
 */
export function ItemPortrait({ item, size = 36, shape = 'square', tint, ink, className = '' }) {
  const tone = SPIRIT_TONE[item?.rarity] ?? SPIRIT_TONE.金色;
  return <Portrait src={item?.portrait} name={item?.name} size={size} shape={shape} tint={tint ?? tone.tint} ink={ink ?? tone.ink} zoom={size >= 48 ? 0.86 : 0.98} className={className} />;
}
