import { t } from '../../../i18n/index.js';
import { number, percent, seconds } from '../../../data/format.js';
import { NumberText } from '../../kit/NumberText.jsx';
import { Popover } from '../../kit/Popover.jsx';
import { Tooltip } from '../../kit/Tooltip.jsx';
import { Icon } from '../../icons/Icon.jsx';
import { Portrait } from '../../kit/Portrait.jsx';
import { KiboKey } from './KiboKey.jsx';
import styles from './Summary.module.css';

/** A kibo's part of a share bar has room for its paw from this share of the whole bar. */
const PAW_ROOM = 0.05;

export function Summary({ replay }) {
  const members = replay.members;
  // The run's length and DPS are read on the dungeon timer, as in game, whichever timeline is on screen.
  const duration = replay.axes.dungeon.duration;
  const split = replay.kiboTotal > 0;
  return (
    <div className={styles.summary}>
      <div className={styles.hero}>
        <span className={styles.heroLabel}>{t('replay.total')}</span>
        <NumberText key={replay.total} value={replay.total} format={(v) => number(v)} duration={900} className={styles.heroValue} />
        {split && (
          <span className={styles.split}>
            <span className={styles.part}>
              <Icon name="user" size={13} />
              {t('replay.characterPart')}
              <span className={styles.partValue}>{number(replay.characterTotal)}</span>
            </span>
            <span className={styles.part}>
              <Icon name="paw" size={13} />
              {t('replay.kiboPart')}
              <span className={styles.partValue}>{number(replay.kiboTotal)}</span>
            </span>
          </span>
        )}
      </div>
      <dl className={styles.stats}>
        <div>
          <dt>{t('replay.dps')}</dt>
          <dd>
            <NumberText value={replay.dps} format={(v) => number(v)} duration={900} />
          </dd>
        </div>
        <div>
          <dt>{t('replay.duration')}</dt>
          <dd>{seconds(duration, 2)}</dd>
        </div>
      </dl>
      <div className={styles.share}>
        <div className={styles.shareHead}>
          <span>{t('replay.share')}</span>
          {replay.warnings.length > 0 && <Warnings warnings={replay.warnings} />}
        </div>
        <div className={styles.bar} role="img" aria-label={members.map((m) => `${m.name} ${percent(m.share)}`).join('，')}>
          {members.map((m) =>
            m.share > 0 ? (
              <Tooltip key={m.position} content={<ShareTip member={m} />}>
                <span className={styles.segment} style={{ flexGrow: m.share, background: `var(--slot-${m.position + 1})`, '--slot': `var(--slot-${m.position + 1})` }}>
                  {m.kiboDamage > 0 && (
                    <span className={styles.kiboPart} style={{ width: `${(m.kiboDamage / m.damage) * 100}%` }}>
                      {m.kiboDamage / replay.total >= PAW_ROOM && <Icon name="paw" size={13} />}
                    </span>
                  )}
                  {m.share >= 0.12 && <span className={styles.segmentLabel}>{percent(m.share, 0)}</span>}
                </span>
              </Tooltip>
            ) : null,
          )}
        </div>
        <ul className={styles.legend}>
          {members.map((m) => (
            <li key={m.position}>
              <span className={styles.swatch} style={{ background: `var(--slot-${m.position + 1})` }} />
              <Portrait src={m.portrait} name={m.name} element={m.element} size={20} shape="round" />
              <span className={styles.legendName}>{m.name}</span>
              <span className={styles.legendValue}>{number(m.damage)}</span>
            </li>
          ))}
          {split && (
            <li className={styles.legendKibo}>
              <KiboKey />
              {t('replay.kiboPart')}
            </li>
          )}
        </ul>
      </div>
    </div>
  );
}

/** A member's share, with what their kibo dealt of it. */
function ShareTip({ member }) {
  return (
    <span className={styles.tip}>
      <span>{`${member.name} · ${number(member.damage)} · ${percent(member.share)}`}</span>
      {member.kiboDamage > 0 && (
        <span className={styles.tipParts}>
          {`${t('replay.characterPart')} ${number(member.characterDamage)} · ${member.kibo?.name ?? t('replay.kiboPart')} ${number(member.kiboDamage)}`}
        </span>
      )}
    </span>
  );
}

function Warnings({ warnings }) {
  return (
    <Popover
      width={360}
      trigger={({ toggle, ref, open }) => (
        <button ref={ref} type="button" className={`${styles.warnings} ${open ? styles.warningsOpen : ''}`} onClick={toggle}>
          <Icon name="warning" size={14} />
          {t('replay.warnings', { n: warnings.length })}
        </button>
      )}
    >
      <div className={styles.warningList}>
        <div className={styles.warningTitle}>{t('replay.warningsTitle')}</div>
        <ul>
          {warnings.map((w, i) => (
            <li key={i}>{w}</li>
          ))}
        </ul>
        <p className={styles.warningHint}>{t('common.missingHint')}</p>
      </div>
    </Popover>
  );
}
