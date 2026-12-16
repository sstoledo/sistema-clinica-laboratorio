// Presentation helpers. The API speaks in states like `result_recorded`; a nurse
// reads "Resultado registrado". Labels live here so every screen agrees.

export const ESTADOS = {
  pending: 'Pendiente',
  in_review: 'En revisión',
  approved: 'Aprobada',
  observed: 'Observada',
  rejected: 'Rechazada',
  in_progress: 'En ejecución',
  result_recorded: 'Resultado registrado',
  delivered: 'Entregada',
  cancelled: 'Cancelada',
}

const TONOS_ESTADO = {
  pending: 'neutral',
  in_review: 'info',
  approved: 'ok',
  observed: 'warn',
  rejected: 'danger',
  in_progress: 'info',
  result_recorded: 'ok',
  delivered: 'ok',
  cancelled: 'neutral',
}

export const ESTADOS_ACTIVIDAD = {
  pending: 'Pendiente',
  in_progress: 'En curso',
  done: 'Completada',
  cancelled: 'Cancelada',
}

const TONOS_ACTIVIDAD = {
  pending: 'neutral',
  in_progress: 'info',
  done: 'ok',
  cancelled: 'neutral',
}

export const estadoLabel = (estado) => ESTADOS[estado] ?? estado
export const estadoTone = (estado) => TONOS_ESTADO[estado] ?? 'neutral'
export const actividadLabel = (estado) => ESTADOS_ACTIVIDAD[estado] ?? estado
export const actividadTone = (estado) => TONOS_ACTIVIDAD[estado] ?? 'neutral'
export const prioridadLabel = (p) => (p === 'urgent' ? 'Urgente' : 'Rutina')
export const prioridadTone = (p) => (p === 'urgent' ? 'danger' : 'neutral')

// Los roles se guardan con claves técnicas porque el simulador las usa para
// encontrar al médico y al laboratorista; aquí se convierten en texto visible.
const ROLES = {
  direccion: 'Dirección',
  medico: 'Médico',
  laboratorio: 'Laboratorio',
  recepcion: 'Recepción',
  'role-direccion': 'Dirección',
  'role-medico': 'Médico',
  'role-laboratorio': 'Laboratorio',
  'role-recepcion': 'Recepción',
}
export const rolLabel = (rol) => ROLES[rol] ?? rol

const TIPOS_NOTIFICACION = {
  result_ready: 'Resultado disponible',
}
export const tipoNotificacionLabel = (tipo) => TIPOS_NOTIFICACION[tipo] ?? tipo

// Se mantienen ambos códigos: los históricos ya usan español y los escenarios
// generados antes de la traducción todavía pueden traer los códigos viejos.
const MOTIVOS = {
  incomplete_data: 'Datos incompletos',
  datos_incompletos: 'Datos incompletos',
  duplicate: 'Duplicado',
  duplicado: 'Duplicado',
  examen_no_corresponde: 'Examen no corresponde',
  prioridad_incorrecta: 'Prioridad incorrecta',
  muestra_insuficiente: 'Muestra insuficiente',
}
export const motivoLabel = (motivo) => MOTIVOS[motivo] ?? motivo

const fechaHora = new Intl.DateTimeFormat('es-PE', {
  day: '2-digit',
  month: 'short',
  year: 'numeric',
  hour: '2-digit',
  minute: '2-digit',
})

const soloFecha = new Intl.DateTimeFormat('es-PE', {
  day: '2-digit',
  month: 'short',
  year: 'numeric',
})

export function fecha(iso) {
  if (!iso) return '—'
  const d = new Date(iso)
  return Number.isNaN(d.getTime()) ? '—' : fechaHora.format(d)
}

export function fechaCorta(iso) {
  if (!iso) return '—'
  const d = new Date(iso)
  return Number.isNaN(d.getTime()) ? '—' : soloFecha.format(d)
}

const numero1 = new Intl.NumberFormat('es-PE', { maximumFractionDigits: 1 })

export function numero(valor, unidad = '') {
  if (valor === null || valor === undefined) return '—'
  const texto = numero1.format(valor)
  if (!unidad || unidad === '%') return unidad === '%' ? `${texto} %` : texto
  return `${texto} ${unidad}`
}

/** Today as the YYYY-MM-DD an <input type="date"> expects. */
export const hoyISO = () => new Date().toISOString().slice(0, 10)

/** First day of the current month, the default report window. */
export function inicioDeMesISO() {
  const now = new Date()
  return new Date(Date.UTC(now.getUTCFullYear(), now.getUTCMonth(), 1)).toISOString().slice(0, 10)
}

export function inicioDeAnioISO() {
  const now = new Date()
  return new Date(Date.UTC(now.getUTCFullYear(), 0, 1)).toISOString().slice(0, 10)
}
