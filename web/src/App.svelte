<script>
  import { onMount } from 'svelte'
  import { api } from './lib/api.js'
  import { session, can } from './lib/session.svelte.js'
  import { route, startRouter, navigate } from './lib/router.svelte.js'

  import Layout from './lib/components/Layout.svelte'
  import Login from './pages/Login.svelte'
  import Panel from './pages/Panel.svelte'
  import Solicitudes from './pages/Solicitudes.svelte'
  import SolicitudDetalle from './pages/SolicitudDetalle.svelte'
  import Aprobaciones from './pages/Aprobaciones.svelte'
  import Resultados from './pages/Resultados.svelte'
  import Actividades from './pages/Actividades.svelte'
  import Reportes from './pages/Reportes.svelte'
  import Simulador from './pages/Simulador.svelte'
  import Procesos from './pages/Procesos.svelte'
  import Notificaciones from './pages/Notificaciones.svelte'

  // What each route needs. A screen the role cannot use is not rendered at all,
  // and a deep link to it lands on the panel instead of an empty page.
  const REQUERIDOS = {
    panel: 'panel:ver',
    solicitudes: 'solicitudes:ver',
    aprobaciones: 'aprobaciones:crear',
    resultados: null,
    actividades: 'actividades:ver',
    reportes: 'reportes:ver',
    simulador: 'config:gestionar',
    notificaciones: 'notificaciones:ver',
    procesos: null,
  }

  onMount(async () => {
    startRouter()
    try {
      session.user = await api.me()
    } catch {
      session.user = null
    } finally {
      session.ready = true
    }
  })

  $effect(() => {
    if (!session.ready || !session.user) return
    const destino = route.parts[0]
    const permiso = REQUERIDOS[destino]
    if (!(destino in REQUERIDOS)) {
      navigate('/panel')
      return
    }
    if (permiso && !can(permiso)) navigate('/panel')
  })
</script>

{#if !session.ready}
  <div class="login-wrap">
    <p class="muted">Cargando sesión…</p>
  </div>
{:else if !session.user}
  <Login />
{:else}
  <Layout>
    {#if route.parts[0] === 'panel'}
      <Panel />
    {:else if route.parts[0] === 'solicitudes' && route.parts[1]}
      <SolicitudDetalle id={route.parts[1]} />
    {:else if route.parts[0] === 'solicitudes'}
      <Solicitudes />
    {:else if route.parts[0] === 'aprobaciones'}
      <Aprobaciones />
    {:else if route.parts[0] === 'resultados'}
      <Resultados />
    {:else if route.parts[0] === 'actividades'}
      <Actividades />
    {:else if route.parts[0] === 'reportes'}
      <Reportes />
    {:else if route.parts[0] === 'simulador'}
      <Simulador />
    {:else if route.parts[0] === 'procesos'}
      <Procesos />
    {:else if route.parts[0] === 'notificaciones'}
      <Notificaciones />
    {:else}
      <Panel />
    {/if}
  </Layout>
{/if}
