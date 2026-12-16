<script>
  import { onMount } from 'svelte'
  import { api } from '../lib/api.js'
  import { navigate } from '../lib/router.svelte.js'
  import { notify, fail } from '../lib/toast.svelte.js'
  import { fecha, tipoNotificacionLabel } from '../lib/format.js'

  let notificaciones = $state([])
  let noLeidas = $state(0)
  let soloNoLeidas = $state(false)
  let escenario = $state('real')
  let cargando = $state(true)
  let error = $state('')

  async function cargar() {
    cargando = true
    error = ''
    try {
      const data = await api.notificaciones({
        solo_no_leidas: soloNoLeidas ? 'true' : '',
        escenario,
      })
      notificaciones = data.notificaciones ?? []
      noLeidas = data.no_leidas ?? 0
    } catch (e) {
      error = e.message
    } finally {
      cargando = false
    }
  }

  onMount(cargar)

  async function marcar(notificacion) {
    try {
      await api.marcarLeida(notificacion.id)
      notify('Notificación marcada como leída')
      await cargar()
    } catch (e) {
      fail(e)
    }
  }
</script>

<div class="card">
  <div class="card-head">
    <div>
      <h2>Bandeja personal</h2>
      <p>El destinatario sale de la sesión: nadie lee la bandeja de otra persona.</p>
    </div>
    <div class="row">
      <span class="badge {noLeidas > 0 ? 'warn' : 'neutral'}">{noLeidas} sin leer</span>
      <div class="field">
        <span>Datos</span>
        <select bind:value={escenario} onchange={cargar}>
          <option value="real">Reales</option>
          <option value="simulated">Simulados</option>
        </select>
      </div>
      <button class="btn ghost sm" onclick={() => { soloNoLeidas = !soloNoLeidas; cargar() }}>
        {soloNoLeidas ? 'Ver todas' : 'Solo no leídas'}
      </button>
    </div>
  </div>

  {#if escenario === 'simulated'}
    <div class="alert warn">
      Bandeja del escenario <strong>simulado</strong>: notificaciones generadas por el simulador,
      no de la operación real.
    </div>
  {/if}

  {#if error}
    <div class="alert error">{error}</div>
  {/if}

  {#if cargando}
    <p class="empty">Cargando bandeja…</p>
  {:else if notificaciones.length === 0}
    <p class="empty">No hay notificaciones.</p>
  {:else}
    <table>
      <thead>
        <tr>
          <th>Solicitud</th>
          <th>Tipo</th>
          <th>Enviada</th>
          <th>Estado</th>
          <th></th>
        </tr>
      </thead>
      <tbody>
        {#each notificaciones as notificacion (notificacion.id)}
          <tr>
            <td class="mono">{notificacion.solicitud_codigo}</td>
            <td>{tipoNotificacionLabel(notificacion.tipo)}</td>
            <td class="muted small">{fecha(notificacion.enviada_en)}</td>
            <td>
              {#if notificacion.leida_en}
                <span class="badge neutral">Leída {fecha(notificacion.leida_en)}</span>
              {:else}
                <span class="badge info">Nueva</span>
              {/if}
            </td>
            <td>
              <div class="row" style="justify-content: flex-end">
                <button
                  class="btn ghost sm"
                  onclick={() => navigate(`/solicitudes/${notificacion.solicitud_id}`)}
                >
                  Abrir
                </button>
                {#if !notificacion.leida_en}
                  <button class="btn sm" onclick={() => marcar(notificacion)}>Marcar leída</button>
                {/if}
              </div>
            </td>
          </tr>
        {/each}
      </tbody>
    </table>
  {/if}
</div>
