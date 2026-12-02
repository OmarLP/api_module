// Conservamos funciones vacías o limpiadoras por si algún otro archivo las importa,
// sin guardar tokens en localStorage.
export function setTokens() {}
export function getAccessToken() {
    return null;
}
export function getRefreshToken() {
    return null;
}
export function clearTokens() {
    localStorage.removeItem('access_token');
    localStorage.removeItem('refresh_token');
}

let isRefreshing = false;
let refreshPromise = null;

async function refrescarSesion() {
    if (isRefreshing && refreshPromise) {
        return refreshPromise;
    }

    isRefreshing = true;
    refreshPromise = fetch('/api/refresh', {
        method: 'POST',
        credentials: 'same-origin',
        headers: { 'Content-Type': 'application/json' }
    })
        .then(res => res.ok)
        .catch(() => false)
        .finally(() => {
            isRefreshing = false;
            refreshPromise = null;
        });

    return refreshPromise;
}

// Wrapper alrededor de fetch() para manejar autenticación con cookies y refresco automático
export async function authFetch(url, options = {}) {
    const fetchOptions = {
        ...options,
        credentials: options.credentials || 'same-origin',
        headers: {
            ...(options.headers || {})
        }
    };

    let response = await fetch(url, fetchOptions);

    // Evitar intentar refrescar si la petición ya es /api/refresh o /api/logout
    const esRutaAuth = url.startsWith('/api/refresh') || url.startsWith('/api/logout');

    if (response.status === 401 && !esRutaAuth) {
        const renovado = await refrescarSesion();

        if (renovado) {
            // El backend actualizó la cookie access_token; reintentamos la petición original
            response = await fetch(url, fetchOptions);
        } else {
            clearTokens();
            window.location.href = '/login';
        }
    }

    return response;
}