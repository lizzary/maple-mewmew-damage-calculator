import { useState } from 'react';
import { t } from '../../../i18n/index.js';
import { number, percent } from '../../../data/format.js';
import { Portrait } from '../../kit/Portrait.jsx';
import { Tooltip } from '../../kit/Tooltip.jsx';
import { Icon } from '../../icons/Icon.jsx';
import styles from './Breakdown.module.css';

const VISIBLE = 6;

export function Breakdown({ replay }) {
  const max = Math.max(1, ...replay.breakdown.flatMap((b) => b.skills.map((s) => s.damage)));
  return (
    <section className={styles.breakdown}>
      <header className={styles.head}>
        <span className={styles.title}>{t('replay.breakdown')}</span>
      </header>
      <div className={styles.members}>
        {replay.breakdown.map((b) => (
          <MemberBreakdown key={b.position} data={b} member={replay.memberAt[b.position]} total={replay.total} max={max} />
        ))}
      </div>
    </section>
  );
}

function MemberBreakdown({ data, member, total, max }) {
  const [all, setAll] = useState(false);
  const skills = all ? data.skills : data.skills.slice(0, VISIBLE);
  const slot = `var(--slot-${member.position + 1})`;
  return (
    <div className={styles.member} style={{ '--slot': slot }}>
      <div className={styles.memberHead}>
        <Portrait src={member.portrait} name={member.name} element={member.element} size={26} shape="round" />
        <span className={styles.memberName}>{member.name}</span>
        <span className={styles.memberTotal}>{number(data.total)}</span>
        <span className={styles.memberShare}>{percent(total > 0 ? data.total / total : 0, 1)}</span>
      </div>
      {data.skills.length === 0 ? (
        <p className={styles.none}>{t('replay.noDamage')}</p>
      ) : (
        <ul className={styles.skills}>
          {skills.map((s) => (
            <li key={s.key} className={`${styles.skill} ${s.kibo ? styles.kibo : ''}`}>
              <span className={styles.skillName} title={s.kibo ? `${member.kibo?.name ?? t('replay.kiboPart')} · ${s.name}` : s.name}>
                {s.kibo && <Icon name="paw" size={12} className={styles.paw} />}
                <span className={styles.skillText}>{s.name}</span>
              </span>
              <Tooltip content={`${s.kibo ? `${member.kibo?.name ?? t('replay.kiboPart')} · ` : ''}${s.name} · ${number(s.damage)} · ${t('replay.hits', { n: s.count })}`}>
                <span className={styles.barCell}>
                  <span className={styles.bar} style={{ width: `${Math.max(1.5, (s.damage / max) * 100)}%` }} />
                </span>
              </Tooltip>
              <span className={styles.value}>{number(s.damage)}</span>
              <span className={styles.count}>×{s.count}</span>
            </li>
          ))}
        </ul>
      )}
      {data.skills.length > VISIBLE && (
        <button type="button" className={styles.more} onClick={() => setAll((a) => !a)}>
          {all ? t('common.less') : t('common.more')}
          <Icon name={all ? 'chevronUp' : 'chevronDown'} size={13} />
        </button>
      )}
    </div>
  );
}
