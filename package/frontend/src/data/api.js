// HTTP client for the Go service. Every backend call in the app goes through here.
import { backend } from './endpoint.js';

export class ApiError extends Error {
  /**
   * @param {string} message server message or a code such as 'offline'
   * @param {{status?: number, step?: number, slot?: number, reason?: string, offline?: boolean}} details
   */
  constructor(message, details = {}) {
    super(message);
    this.name = 'ApiError';
    Object.assign(this, details);
  }
}

async function request(path, { method = 'GET', body, signal } = {}) {
  if (backend.invalid) throw new ApiError('offline', { offline: true });
  let response;
  try {
    response = await fetch(`${backend.base}/api${path}`, {
      method,
      signal,
      cache: method === 'GET' || method === 'HEAD' ? 'no-store' : undefined,
      headers: body === undefined ? undefined : { 'Content-Type': 'application/json' },
      body: body === undefined ? undefined : JSON.stringify(body),
    });
  } catch (error) {
    if (error?.name === 'AbortError') throw error;
    throw new ApiError('offline', { offline: true });
  }
  const text = await response.text();
  let data = null;
  try {
    data = text ? JSON.parse(text) : null;
  } catch {
    data = null;
  }
  if (!response.ok) {
    throw new ApiError(data?.error ?? response.statusText, {
      status: response.status,
      step: data?.step,
      slot: data?.slot,
      reason: data?.reason ?? data?.error,
      // The service answers every error with a JSON body; a bare 5xx comes from a proxy
      // in front of a service that is not running.
      offline: response.status >= 500 && data?.error == null,
    });
  }
  return { data, status: response.status };
}

const json = async (pending) => (await pending).data;

export const api = {
  catalog: (signal) => json(request('/catalog', { signal })),
  simulate: (body, signal) => json(request('/simulate', { method: 'POST', body, signal })),
  probe: (body, signal) => json(request('/probe', { method: 'POST', body, signal })),
  // Local mode only: the running program's version, and updates from GitHub Releases.
  version: (signal) => json(request('/version', { signal })),
  checkUpdate: (signal) => json(request('/update/check', { signal })),
  /** Resolves to {status, data}: 202 once the installer has taken over, 200 when nothing newer exists. */
  installUpdate: () => request('/update', { method: 'POST' }),
};
