import { cloneElement, useCallback, useEffect, useId, useLayoutEffect, useRef, useState } from 'react';
import { createPortal } from 'react-dom';
import styles from './Tooltip.module.css';

const OPEN_DELAY = 320;
const LONG_PRESS = 420;

/**
 * Hover / focus tooltip. On touch screens it opens by a long press (`touch="press"`), by a
 * tap that also closes it again (`touch="tap"`, for things that do nothing else when tapped),
 * or not at all (`touch="none"`, for a control a tap already uses). `tone="paper"` draws a
 * light card for longer, richer content. The child must accept a ref and DOM event handlers.
 */
export function Tooltip({ content, side = 'top', children, disabled = false, delay = OPEN_DELAY, tone = 'ink', touch = 'press' }) {
  const [open, setOpen] = useState(false);
  const [pos, setPos] = useState(null);
  const anchor = useRef(null);
  const tip = useRef(null);
  const timer = useRef(0);
  const id = useId();

  const show = useCallback(
    (wait) => {
      if (disabled || !content) return;
      clearTimeout(timer.current);
      timer.current = setTimeout(() => setOpen(true), wait);
    },
    [content, disabled],
  );
  const hide = useCallback(() => {
    clearTimeout(timer.current);
    setOpen(false);
  }, []);

  useEffect(() => () => clearTimeout(timer.current), []);
  useEffect(() => {
    if (!open) return undefined;
    const close = () => setOpen(false);
    window.addEventListener('scroll', close, true);
    return () => window.removeEventListener('scroll', close, true);
  }, [open]);
  // A tapped tooltip stays until the next tap somewhere else.
  useEffect(() => {
    if (!open || touch !== 'tap') return undefined;
    const away = (e) => {
      if (!anchor.current?.contains(e.target)) setOpen(false);
    };
    document.addEventListener('pointerdown', away, true);
    return () => document.removeEventListener('pointerdown', away, true);
  }, [open, touch]);

  useLayoutEffect(() => {
    if (!open || !anchor.current || !tip.current) return;
    const a = anchor.current.getBoundingClientRect();
    const t = tip.current.getBoundingClientRect();
    const margin = 8;
    let place = side;
    if (place === 'top' && a.top - t.height - margin < 4) place = 'bottom';
    if (place === 'bottom' && a.bottom + t.height + margin > window.innerHeight - 4) place = 'top';
    let top = place === 'top' ? a.top - t.height - margin : place === 'bottom' ? a.bottom + margin : a.top + a.height / 2 - t.height / 2;
    let left = place === 'left' ? a.left - t.width - margin : place === 'right' ? a.right + margin : a.left + a.width / 2 - t.width / 2;
    left = Math.max(6, Math.min(window.innerWidth - t.width - 6, left));
    top = Math.max(6, top);
    setPos({ top, left, place });
  }, [open, side, content]);

  const child = cloneElement(children, {
    ref: (node) => {
      anchor.current = node;
      const { ref } = children.props;
      if (typeof ref === 'function') ref(node);
      else if (ref) ref.current = node;
    },
    'aria-describedby': open ? id : undefined,
    onPointerEnter: (e) => {
      children.props.onPointerEnter?.(e);
      if (e.pointerType === 'mouse') show(delay);
    },
    onPointerLeave: (e) => {
      children.props.onPointerLeave?.(e);
      if (e.pointerType === 'mouse' || touch !== 'tap') hide();
    },
    onPointerDown: (e) => {
      children.props.onPointerDown?.(e);
      if (e.pointerType === 'mouse') hide();
      else if (touch === 'press') show(LONG_PRESS);
    },
    onPointerUp: (e) => {
      children.props.onPointerUp?.(e);
      if (e.pointerType === 'mouse') return;
      if (touch === 'tap') {
        if (open) hide();
        else show(0);
      } else if (touch === 'press') {
        clearTimeout(timer.current);
        if (open) setTimeout(hide, 1400);
      }
    },
    onFocus: (e) => {
      children.props.onFocus?.(e);
      if (e.target.matches?.(':focus-visible')) show(0);
    },
    onBlur: (e) => {
      children.props.onBlur?.(e);
      hide();
    },
    onKeyDown: (e) => {
      children.props.onKeyDown?.(e);
      if (e.key === 'Escape' && open) hide();
    },
  });

  return (
    <>
      {child}
      {open &&
        createPortal(
          <div
            ref={tip}
            id={id}
            role="tooltip"
            className={`${styles.tip} ${tone === 'paper' ? styles.paper : ''} ${pos ? styles[pos.place] : ''}`}
            style={pos ? { top: pos.top, left: pos.left } : { visibility: 'hidden', top: 0, left: 0 }}
          >
            {content}
          </div>,
          document.body,
        )}
    </>
  );
}
