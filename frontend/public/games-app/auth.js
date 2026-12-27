const AUTH_TOKEN_KEY = 'auth_token';
const AUTH_USER_KEY = 'auth_user';
const REFRESH_TOKEN_KEY = 'refresh_token';
const TOKEN_EXPIRES_AT_KEY = 'token_expires_at';

const JWT_AUTH_ERROR_CODES = new Set([
  'UNAUTHORIZED',
  'INVALID_AUTH_HEADER',
  'EMPTY_TOKEN',
  'TOKEN_EXPIRED',
  'INVALID_TOKEN',
  'TOKEN_REVOKED',
  'USER_NOT_FOUND',
  'USER_INACTIVE',
  'SESSION_BINDING_MISMATCH',
]);

let inFlightRefresh = null;
let refreshRequestSeq = 0;

export function getAuthToken() {
  try {
    return (localStorage.getItem(AUTH_TOKEN_KEY) || '').trim();
  } catch {
    return '';
  }
}

export function getStoredUserId() {
  try {
    const raw = localStorage.getItem(AUTH_USER_KEY);
    if (!raw) return null;
    const id = Number(JSON.parse(raw)?.id);
    return Number.isFinite(id) && id > 0 ? id : null;
  } catch {
    return null;
  }
}

export function unwrapApi(body) {
  return body && typeof body === 'object' && 'code' in body && 'data' in body ? body.data : body;
}

export function isJwtAuthFailure(status, body) {
  if (status !== 401) return false;
  return Boolean(body && typeof body === 'object' && typeof body.code === 'string' && JWT_AUTH_ERROR_CODES.has(body.code));
}

function clearStaleTokensIfUnchanged(failedAccessToken, failedRefreshToken) {
  try {
    const currentAccess = (localStorage.getItem(AUTH_TOKEN_KEY) || '').trim();
    const currentRefresh = (localStorage.getItem(REFRESH_TOKEN_KEY) || '').trim();
    if (failedAccessToken && currentAccess && currentAccess !== failedAccessToken) {
      return false;
    }
    if (failedRefreshToken && currentRefresh && currentRefresh !== failedRefreshToken) {
      return false;
    }
    localStorage.removeItem(AUTH_TOKEN_KEY);
    localStorage.removeItem(REFRESH_TOKEN_KEY);
    localStorage.removeItem(AUTH_USER_KEY);
    localStorage.removeItem(TOKEN_EXPIRES_AT_KEY);
    return true;
  } catch {
    return false;
  }
}

function notifyHostAuthExpired(failedAccessToken) {
  if (window.parent && window.parent !== window) {
    window.parent.postMessage(
      { type: 'games:auth-expired', failedAccessToken: failedAccessToken || '' },
      location.origin
    );
  }
}

function requestHostTokenRefresh(failedAccessToken) {
  if (!window.parent || window.parent === window) {
    return Promise.resolve(null);
  }
  const requestId = `games-refresh-${Date.now()}-${++refreshRequestSeq}`;
  return new Promise(resolve => {
    let settled = false;
    const finish = result => {
      if (settled) return;
      settled = true;
      clearTimeout(timer);
      window.removeEventListener('message', onMessage);
      resolve(result);
    };
    const onMessage = event => {
      if (event.origin !== location.origin) return;
      const msg = event.data;
      if (!msg || typeof msg !== 'object') return;
      if (msg.type === 'games:refresh-token-result' && msg.requestId === requestId) {
        finish(msg);
      }
    };
    const timer = setTimeout(() => finish(null), 12_000);
    window.addEventListener('message', onMessage);
    window.parent.postMessage(
      { type: 'games:refresh-token', requestId, failedAccessToken: failedAccessToken || '' },
      location.origin
    );
  });
}

async function directRefreshToken(failedAccessToken) {
  let refreshToken = '';
  try {
    refreshToken = (localStorage.getItem(REFRESH_TOKEN_KEY) || '').trim();
  } catch {
    return { ok: false, authRejected: true, token: '' };
  }
  if (!refreshToken) {
    clearStaleTokensIfUnchanged(failedAccessToken, '');
    return { ok: false, authRejected: true, token: '' };
  }

  let response;
  try {
    response = await fetch('/api/v1/auth/refresh', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ refresh_token: refreshToken }),
      signal: AbortSignal.timeout(10_000),
    });
  } catch {
    return { ok: false, authRejected: false, token: '' };
  }

  const body = await response.json().catch(() => ({}));
  if (response.ok && body && body.code === 0 && body.data?.access_token) {
    try {
      // Avoid clobbering a newer session written concurrently by another tab.
      if ((localStorage.getItem(REFRESH_TOKEN_KEY) || '').trim() === refreshToken) {
        localStorage.setItem(AUTH_TOKEN_KEY, body.data.access_token);
        if (body.data.expires_in) {
          localStorage.setItem(TOKEN_EXPIRES_AT_KEY, String(Date.now() + body.data.expires_in * 1000));
        }
        if (body.data.refresh_token) {
          localStorage.setItem(REFRESH_TOKEN_KEY, body.data.refresh_token);
        }
      }
    } catch { /* ignore storage errors */ }
    return { ok: true, authRejected: false, token: getAuthToken() || body.data.access_token };
  }

  const latest = getAuthToken();
  if (latest && latest !== failedAccessToken) {
    return { ok: true, authRejected: false, token: latest };
  }

  const authRejected = response.status === 401 || response.status === 403;
  if (authRejected) {
    clearStaleTokensIfUnchanged(failedAccessToken, refreshToken);
    notifyHostAuthExpired(failedAccessToken);
  }
  return { ok: false, authRejected, token: '' };
}

export function refreshAccessToken(failedAccessToken) {
  const latest = getAuthToken();
  if (latest && failedAccessToken && latest !== failedAccessToken) {
    return Promise.resolve({ ok: true, authRejected: false, token: latest });
  }
  if (inFlightRefresh) return inFlightRefresh;

  inFlightRefresh = (async () => {
    const hostResult = await requestHostTokenRefresh(failedAccessToken);
    if (hostResult) {
      if (hostResult.ok) {
        return { ok: true, authRejected: false, token: hostResult.token || getAuthToken() };
      }
      return {
        ok: false,
        authRejected: Boolean(hostResult.authCleared || hostResult.authRejected),
        token: '',
      };
    }
    return directRefreshToken(failedAccessToken);
  })().finally(() => {
    inFlightRefresh = null;
  });

  return inFlightRefresh;
}

/**
 * Auth-aware fetch wrapper for the embedded Games Hub app.
 * Automatically attaches Sub2API JWT, refreshes expired tokens on 401 (via host
 * Vue app or direct /api/v1/auth/refresh), and falls back to guest mode on
 * optional-auth endpoints if the session is permanently expired.
 */
export async function gameFetch(path, options = {}) {
  const {
    method = 'GET',
    body = undefined,
    headers: extraHeaders = {},
    timeoutMs = 10_000,
    signal = undefined,
    optionalAuth = true,
  } = options;

  const exec = async jwt => {
    const headers = { ...extraHeaders };
    if (jwt) headers.Authorization = `Bearer ${jwt}`;
    const init = {
      method,
      headers,
      signal: signal ?? AbortSignal.timeout(timeoutMs),
    };
    if (body !== undefined) {
      init.body = body;
    }
    const response = await fetch(path, init);
    const parsed = await response.json().catch(() => ({}));
    return { response, body: parsed };
  };

  const initialJwt = getAuthToken();
  let result = await exec(initialJwt);

  if (initialJwt && isJwtAuthFailure(result.response.status, result.body)) {
    const refreshed = await refreshAccessToken(initialJwt);
    if (refreshed.ok && refreshed.token) {
      result = await exec(refreshed.token);
    } else if (refreshed.authRejected && optionalAuth) {
      // Session is expired/invalid; retry anonymously on optional-auth endpoints
      // so the Games Hub remains usable in guest mode instead of looping 401 forever.
      result = await exec('');
    }
  }

  return result;
}
