<script>
  import { onMount } from 'svelte'
  import { api } from '../lib/api.js'
  import { navigate } from '../lib/router.svelte.js'
  import { notify, fail } from '../lib/toast.svelte.js'
  import { estadoLabel, estadoTone, fecha, prioridadLabel, prioridadTone } from '../lib/format.js'
  import Badge from '../lib/components/Badge.svelte'

  let solicitudes = $state([])
  let cargando = $state(true)
  let error = $state('')
  let ocupado = $state(false)

  let seleccionada = $state(null)
  let decision = $state('approved')
  let motivo = $state('')
  let comentario = $state('')

  async function cargar() {
    cargando = true
    error = ''
    try {
      const data = await api.solicitudes({ estado: 'in_review', limit: 200 })
      solicitudes = data.solicitudes ?? []
    } catch (e) {
      error = e.message
    } finally {
      cargando = false
    }
  }

  onMount(cargar)

  function abrir(solicitud, tipo) {
    seleccionada = solicitud.id
    decision = tipo
    motivo = ''
    comentario = ''
  }

  async function aprobar(solicitud) {
    ocupado = true
    try {
      await api.decidir(solicitud.id, { decision: 'approved', motivo_codigo: '', comentario: '' })
      notify(`Solicitud ${solicitud.codigo} aprobada`)
      await cargar()
    } catch (e) {
      fail(e)
    } finally {
      ocupado = false
    }
  }

  async function decidir(evento) {
    evento.preventDefault()
    ocupado = true
    try {
      await api.decidir(seleccionada, {
        decision,
        motivo_codigo: motivo,
        comentario,
      })
      notify('Decisión registrada')
      seleccionada = null
      await cargar()
    } catch (e) {
      fail(e)
    } finally {
      ocupado = false
    }
  }
</script>

<div class="card">
  <div class="card-head">
    <div>
      <h2>Cola de revisión</h2>
      <p>
        Aprobar mueve la solicitud a ejecución. Observar o rechazar exige seleccionar un motivo.
      </p>
    </div>
    <div class="row">
      <span class="badge neutral">{solicitudes.length} en revisión</span>
      <button class="btn ghost" onclick={cargar} disabled={cargando}>Refrescar</button>
    </div>
  </div>

  {#if error}
    <div class="alert error">{error}</div>
  {/if}

  {#if cargando}
    <p class="empty">Cargando cola…</p>
  {:else if solicitudes.length === 0}
    <p class="empty">No hay solicitudes esperando una decisión.</p>
  {:else}
    <table>
      <thead>
        <tr>
          <th>Código</th>
          <th>Paciente</th>
          <th>Examen</th>
          <th>Prioridad</th>
          <th>Estado</th>
          <th>Solicitada</th>
          <th></th>
        </tr>
      </thead>
      <tbody>
        {#each solicitudes as solicitud (solicitud.id)}
          <tr>
            <td class="mono">{solicitud.codigo}</td>
            <td>{solicitud.paciente_nombre}</td>
            <td>
              {solicitud.tipo_examen_nombre}
              <div class="tl-meta">{solicitud.medico_nombre}</div>
            </td>
            <td><Badge label={prioridadLabel(solicitud.prioridad)} tone={prioridadTone(solicitud.prioridad)} /></td>
            <td><Badge label={estadoLabel(solicitud.estado)} tone={estadoTone(solicitud.estado)} /></td>
            <td class="muted small">{fecha(solicitud.fecha_solicitud)}</td>
            <td>
              <div class="row" style="justify-content: flex-end">
                <button class="btn ok sm" onclick={() => aprobar(solicitud)} disabled={ocupado}>Aprobar</button>
                <button class="btn sm" onclick={() => abrir(solicitud, 'observed')} disabled={ocupado}>Observar</button>
                <button class="btn danger sm" onclick={() => abrir(solicitud, 'rejected')} disabled={ocupado}>
                  Rechazar
                </button>
                <button class="btn ghost sm" onclick={() => navigate(`/solicitudes/${solicitud.id}`)}>
                  Ver
                </button>
              </div>
            </td>
          </tr>

          {#if seleccionada === solicitud.id}
            <tr>
              <td colspan="7">
                <form onsubmit={decidir} class="form-grid" style="padding: 8px 0">
                  <div class="field">
                    <span>Decisión</span>
                    <div class="row">
                      <Badge label={estadoLabel(decision)} tone={estadoTone(decision)} />
                      <span class="muted small">{solicitud.codigo}</span>
                    </div>
                  </div>
                  <label class="field">
                    <span>Motivo</span>
                    <select bind:value={motivo} required>
                      <option value="">Seleccione un motivo</option>
                      <option value="datos_incompletos">Datos incompletos</option>
                      <option value="duplicate">Duplicado</option>
                      <option value="muestra_insuficiente">Muestra insuficiente</option>
                      <option value="examen_no_corresponde">El examen no corresponde</option>
                      <option value="prioridad_incorrecta">Prioridad incorrecta</option>
                    </select>
                  </label>
                  <label class="field">
                    <span>Comentario</span>
                    <input bind:value={comentario} />
                  </label>
                  <div class="field">
                    <span>&nbsp;</span>
                    <div class="row">
                      <button class="btn primary" type="submit" disabled={ocupado}>Registrar decisión</button>
                      <button class="btn ghost" type="button" onclick={() => (seleccionada = null)}>Cancelar</button>
                    </div>
                  </div>
                </form>
              </td>
            </tr>
          {/if}
        {/each}
      </tbody>
    </table>
  {/if}
</div>
