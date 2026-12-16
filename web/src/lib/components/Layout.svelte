<script>
  import { session, can, canAny } from '../session.svelte.js'
  import { route, navigate } from '../router.svelte.js'
  import { api } from '../api.js'
  import { toast, fail } from '../toast.svelte.js'
  import { rolLabel } from '../format.js'

  let { children } = $props()

  const NAV = [
    { path: '/panel', label: 'Panel de control', icon: '◧', permiso: 'panel:ver' },
    { path: '/solicitudes', label: 'Solicitudes', icon: '≡', permiso: 'solicitudes:ver' },
    { path: '/aprobaciones', label: 'Aprobaciones', icon: '✓', permiso: 'aprobaciones:crear' },
    { path: '/resultados', label: 'Resultados', icon: '⊕', permiso: 'resultados:registrar', alterno: 'resultados:validar' },
    { path: '/actividades', label: 'Actividades', icon: '◷', permiso: 'actividades:ver' },
    { path: '/reportes', label: 'Reportes', icon: '▤', permiso: 'reportes:ver' },
    { path: '/simulador', label: 'Simulador de mejoras', icon: '⇄', permiso: 'config:gestionar' },
    { path: '/procesos', label: 'Procesos', icon: '◇' },
    { path: '/notificaciones', label: 'Notificaciones', icon: '✉', permiso: 'notificaciones:ver' },
  ]

  const items = $derived(
    NAV.filter((item) => !item.permiso || can(item.permiso) || (item.alterno && can(item.alterno))),
  )

  const TITULOS = {
    panel: ['Panel de control', 'Indicadores del periodo y cola viva del proceso'],
    solicitudes: ['Solicitudes', 'Registro y seguimiento de exámenes de laboratorio'],
    aprobaciones: ['Aprobaciones', 'Aprobar, observar o rechazar solicitudes en revisión'],
    resultados: ['Resultados', 'Registro en laboratorio y validación médica'],
    actividades: ['Actividades', 'Responsables, fechas límite y avance'],
    reportes: ['Reportes de desempeño', 'Línea base, meta y valor calculado por indicador'],
    simulador: ['Simulador de mejoras', 'Escenario simulado con semilla fija, aislado de los datos reales'],
    procesos: ['Procesos', 'Documentación del proceso y sus etapas'],
    notificaciones: ['Notificaciones', 'Bandeja personal del usuario en sesión'],
  }

  const cabecera = $derived(TITULOS[route.parts[0]] ?? ['Clínica San Pedro', 'Sistema de laboratorio'])

  function activo(item) {
    return route.parts[0] === item.path.slice(1)
  }

  async function salir() {
    try {
      await api.logout()
    } catch (error) {
      // A failed logout still clears the local view: the cookie expires server
      // side anyway, and pretending to stay signed in would be worse.
      fail(error)
    }
    session.user = null
  }
</script>

<div class="shell">
  <aside class="sidebar">
    <div class="brand">
      <div class="brand-mark">SP</div>
      <div>
        <strong>Clínica San Pedro</strong>
        <small>Laboratorio</small>
      </div>
    </div>

    <nav class="nav">
      {#each items as item (item.path)}
        <button class="nav-item" class:active={activo(item)} onclick={() => navigate(item.path)}>
          <span class="nav-icon">{item.icon}</span>
          {item.label}
        </button>
      {/each}
    </nav>

    <div class="sidebar-foot">
      <div class="who">
        <strong>{session.user?.nombre}</strong>
        <span>{rolLabel(session.user?.rol ?? '')}</span>
      </div>
      <button class="btn ghost sm" onclick={salir}>Cerrar sesión</button>
    </div>
  </aside>

  <div class="main">
    <header class="topbar">
      <div>
        <h1>{cabecera[0]}</h1>
        <div class="topbar-sub">{cabecera[1]}</div>
      </div>
      <span class="badge info">{session.user?.email}</span>
    </header>

    <main class="content">
      {@render children()}
    </main>
  </div>
</div>

{#if toast.message}
  <div class="toast {toast.kind}">{toast.message}</div>
{/if}
