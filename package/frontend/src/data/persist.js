// Local persistence of the working session. Nothing leaves the browser.
const KEY = 'maple.session.v1';

export function loadSaved() {
  try {
    const raw = localStorage.getItem(KEY);
    return raw ? JSON.parse(raw) : null;
  } catch {
    return null;
  }
}

let timer = null;
export function saveLater(snapshot) {
  clearTimeout(timer);
  timer = setTimeout(() => {
    try {
      localStorage.setItem(KEY, JSON.stringify({ version: 1, ...snapshot }));
    } catch {
      /* storage full or disabled */
    }
  }, 250);
}
