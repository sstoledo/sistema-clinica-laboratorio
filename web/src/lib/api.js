// Thin client for the Go API. Every call goes through one place, so the error
// envelope ({"error": code, "message": text}) is unwrapped exactly once and the
// session cookie travels with every request.

async function request(path, { method = 'GET', body } = {}) {
  const init = { method, credentials: 'same-origin' }
  if (body !== undefined) {
    init.headers = { 'Content-Type': 'application/json' }
    init.body = JSON.stringify(body)
  }

  const res = await fetch(`/api${path}`, init)
  const text = await res.text()
  const data = text ? JSON.parse(text) : null

  if (!res.ok) {
    const error = new Error(data?.message || `Error HTTP ${res.status}`)
    error.status = res.status
    error.code = data?.error
    throw error
  }
  return data
}

function query(params = {}) {
  const qs = new URLSearchParams()
  for (const [key, value] of Object.entries(params)) {
    if (value !== undefined && value !== null && value !== '') qs.set(key, value)
  }
  const raw = qs.toString()
  return raw ? `?${raw}` : ''
}

export const api = {
  // session
  login: (email, password) => request('/auth/login', { method: 'POST', body: { email, password } }),
  logout: () => request('/auth/logout', { method: 'POST' }),
  me: () => request('/auth/me'),

  // control panel and reports
  panel: (params) => request(`/panel${query(params)}`),
  reporte: (params) => request(`/reportes/desempeno${query(params)}`),
  simular: (body) => request('/simulador/escenario', { method: 'POST', body }),

  // requests and their workflow
  solicitudes: (params) => request(`/solicitudes${query(params)}`),
  solicitud: (id) => request(`/solicitudes/${id}`),
  crearSolicitud: (body) => request('/solicitudes', { method: 'POST', body }),
  cambiarEstado: (id, estado) => request(`/solicitudes/${id}/estado`, { method: 'PATCH', body: { estado } }),
  decidir: (id, body) => request(`/solicitudes/${id}/aprobaciones`, { method: 'POST', body }),
  resultado: (id) => request(`/solicitudes/${id}/resultado`),
  registrarResultado: (id, body) => request(`/solicitudes/${id}/resultado`, { method: 'POST', body }),
  validarResultado: (id) => request(`/solicitudes/${id}/resultado/validar`, { method: 'POST' }),

  // master data
  pacientes: (params) => request(`/pacientes${query(params)}`),
  crearPaciente: (body) => request('/pacientes', { method: 'POST', body }),
  usuarios: () => request('/usuarios'),
  tiposExamen: () => request('/tipos-examen'),
  sla: () => request('/sla'),
  procesos: () => request('/procesos'),
  proceso: (id) => request(`/procesos/${id}`),

  // activities
  actividades: (params) => request(`/actividades${query(params)}`),
  crearActividad: (body) => request('/actividades', { method: 'POST', body }),
  cambiarActividad: (id, estado) => request(`/actividades/${id}`, { method: 'PATCH', body: { estado } }),

  // inbox
  notificaciones: (params) => request(`/notificaciones${query(params)}`),
  marcarLeida: (id) => request(`/notificaciones/${id}/leida`, { method: 'PATCH' }),
}
