let csrfTokenMemory = '';

export function setCSRFToken(token) {
  csrfTokenMemory = token || '';
}

export function getCSRFToken() {
  return csrfTokenMemory;
}

export async function apiRequest(path, options = {}) {
  const method = (options.method || 'GET').toUpperCase();
  const headers = {
    ...(options.body ? { 'Content-Type': 'application/json' } : {}),
    ...(options.headers || {}),
  };

  if (['POST', 'PUT', 'PATCH', 'DELETE'].includes(method) && csrfTokenMemory) {
    headers['X-CSRF-Token'] = csrfTokenMemory;
  }

  const res = await fetch(path, {
    ...options,
    method,
    headers,
    credentials: 'include',
  });

  const contentType = res.headers.get('content-type') || '';
  if (!res.ok) {
    let errMsg = `HTTP ${res.status}`;
    if (contentType.includes('application/json')) {
      const data = await res.json().catch(() => null);
      if (data && data.error) errMsg = data.error;
    }
    const err = new Error(errMsg);
    err.status = res.status;
    throw err;
  }

  if (contentType.includes('application/json')) {
    return res.json();
  }
  return res;
}

export function roundHalfUp3(val) {
  const num = Number(val);
  if (!Number.isFinite(num)) return '0.000';
  return (Math.round((num + Number.EPSILON) * 1000) / 1000).toFixed(3);
}

export function formatIDR(val) {
  const num = Number(val);
  if (!Number.isFinite(num)) return 'Rp 0';
  return new Intl.NumberFormat('id-ID', {
    style: 'currency',
    currency: 'IDR',
    minimumFractionDigits: 0,
    maximumFractionDigits: 2,
  }).format(num);
}

export function badgeClassForKategori(kat) {
  switch (kat) {
    case 'Sangat Direkomendasikan':
      return 'badge badge-emerald';
    case 'Direkomendasikan':
      return 'badge badge-teal';
    case 'Cukup Direkomendasikan':
      return 'badge badge-amber';
    default:
      return 'badge badge-red';
  }
}
