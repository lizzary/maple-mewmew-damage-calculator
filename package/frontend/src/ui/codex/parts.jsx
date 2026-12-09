// Building blocks for the codex detail panes.
import styles from './parts.module.css';

export function DetailHeader({ media, title, children }) {
  return (
    <header className={styles.header}>
      {media}
      <div className={styles.headerText}>
        <h2 className={styles.headerTitle}>{title}</h2>
        <div className={styles.headerMeta}>{children}</div>
      </div>
    </header>
  );
}

export function Section({ title, aside, children, note }) {
  return (
    <section className={styles.section}>
      <header className={styles.sectionHead}>
        <h3>{title}</h3>
        {aside && <div className={styles.aside}>{aside}</div>}
      </header>
      {children}
      {note && <p className={styles.note}>{note}</p>}
    </section>
  );
}

/** A table whose `highlight` column (by key) is tinted. */
export function ValueTable({ columns, rows, highlight, rowHeader = true, dense = false }) {
  return (
    <div className={styles.tableWrap}>
      <table className={`${styles.table} ${dense ? styles.dense : ''}`}>
        <thead>
          <tr>
            {columns.map((c) => (
              <th key={c.key} className={`${c.key === highlight ? styles.hl : ''} ${c.align === 'left' ? styles.left : ''}`} scope="col">
                {c.label}
              </th>
            ))}
          </tr>
        </thead>
        <tbody>
          {rows.map((row) => (
            <tr key={row.key} className={row.highlight ? styles.rowHl : ''}>
              {columns.map((c, i) =>
                i === 0 && rowHeader ? (
                  <th key={c.key} scope="row">
                    {row.cells[c.key]}
                  </th>
                ) : (
                  <td key={c.key} className={`${c.key === highlight ? styles.hl : ''} ${row.missing?.[c.key] ? styles.missing : ''} ${c.align === 'left' ? styles.left : ''}`}>
                    {row.cells[c.key]}
                  </td>
                ),
              )}
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
}

/** A tiny line of a value across its tiers, with the current tier marked. */
export function Spark({ values, index, width = 72, height = 20, color = 'var(--maple-500)' }) {
  if (!values || values.length < 2) return <span className={styles.sparkFlat} style={{ width }} />;
  const min = Math.min(...values);
  const max = Math.max(...values);
  const span = max - min || 1;
  const x = (i) => 2 + (i / (values.length - 1)) * (width - 4);
  const y = (v) => height - 3 - ((v - min) / span) * (height - 6);
  const d = values.map((v, i) => `${i ? 'L' : 'M'}${x(i).toFixed(1)} ${y(v).toFixed(1)}`).join(' ');
  return (
    <svg width={width} height={height} className={styles.spark} aria-hidden="true">
      <path d={d} fill="none" stroke={color} strokeWidth="1.5" strokeLinejoin="round" opacity="0.55" />
      {index != null && <circle cx={x(index)} cy={y(values[index])} r="3" fill={color} stroke="var(--paper-0)" strokeWidth="1.5" />}
    </svg>
  );
}
