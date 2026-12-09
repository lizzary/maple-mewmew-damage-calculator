import { ICONS } from './paths.jsx';

/**
 * A glyph from the project icon library. Decorative unless `label` is given.
 * @param {{name: string, size?: number, label?: string, className?: string, strokeWidth?: number, style?: object}} props
 */
export function Icon({ name, size = 18, label, className, strokeWidth = 1.75, style }) {
  const glyph = ICONS[name] ?? ICONS.unknown;
  return (
    <svg
      className={className}
      style={style}
      width={size}
      height={size}
      viewBox="0 0 24 24"
      fill="none"
      stroke="currentColor"
      strokeWidth={strokeWidth}
      strokeLinecap="round"
      strokeLinejoin="round"
      role={label ? 'img' : undefined}
      aria-label={label}
      aria-hidden={label ? undefined : true}
      focusable="false"
    >
      {glyph}
    </svg>
  );
}

export function hasIcon(name) {
  return Boolean(ICONS[name]);
}
