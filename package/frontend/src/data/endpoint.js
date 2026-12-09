// Turns the backend address from src/config/backend.js into the origin the HTTP
// client puts in front of /api, and tells local mode from API mode.
import { backendAddress } from '../config/backend.js';

/** The Go server's default port, assumed when an address names only a host. */
export const DEFAULT_PORT = 6543;

/**
 * @param {string} address '', '192.168.1.20', '192.168.1.20:9000', 'http://host:9000', 'https://host/prefix'
 * @returns {{apiMode: boolean, base: string, invalid?: boolean}} `base` has no trailing slash and
 *   is empty in local mode, where requests stay on the page's own origin.
 */
export function resolveBackend(address) {
  const raw = String(address ?? '').trim();
  if (!raw) return { apiMode: false, base: '' };
  const hasScheme = /^[a-z][a-z\d+.-]*:\/\//i.test(raw);
  let url;
  try {
    url = new URL(hasScheme ? raw : `http://${raw}`);
  } catch {
    return { apiMode: true, base: '', invalid: true };
  }
  if (!/^https?:$/.test(url.protocol) || !url.hostname || url.search || url.hash) return { apiMode: true, base: '', invalid: true };
  // URL drops a port equal to the scheme default, so look at what was written.
  if (!hasScheme && !/^(\[[^\]]*\]|[^/:]*):\d+/.test(raw)) url.port = String(DEFAULT_PORT);
  // A path is kept for backends published under a prefix by a reverse proxy.
  return { apiMode: true, base: `${url.origin}${url.pathname.replace(/\/+$/, '')}` };
}

export const backend = resolveBackend(backendAddress);

if (backend.invalid) console.error(`src/config/backend.js: "${backendAddress}" is not a backend address`);

/** True when this build talks to a separately deployed API-only backend. */
export const apiMode = backend.apiMode;
