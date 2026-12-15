<script>
  import { onMount } from 'svelte'
  import { api } from '../lib/api.js'
  import { can } from '../lib/session.svelte.js'
  import { navigate } from '../lib/router.svelte.js'
  import { notify, fail } from '../lib/toast.svelte.js'
  import { estadoLabel, estadoTone, fecha, prioridadLabel, prioridadTone } from '../lib/format.js'
  import Badge from '../lib/components/Badge.svelte'

  let enEjecucion = $state([])
  let porValidar = $state([])
  let cargando = $state(true)
  let error = $state('')
  let ocupado = $state(false)

  let registrando = $state(null)
  let valores = $state('')
  let observacion = $state('')
  const PLACEHOLDER = '{"glucosa": 92, "colesterol": 180}'

  async function cargar() {
    cargando = true
    error = ''
    try {
      const [ejecucion, registrados] = await Promise.all([
        api.solicitudes({ estado: 'in_progress', limit: 200 }),
        api.solicitudes({ estado: 'result_recorded', limit: 200 }),
      ])
      enEjecucion = ejecucion.solicitudes ?? []
      porValidar = registrados.solicitudes ?? []
    } catch (e) {
      error = e.message
    } finally {
      cargando = false
    }
  }

  onMount(cargar)

  async function guardar(evento) {
    evento.preventDefault()
    let parsed
    try {
      parsed = valores.trim() ? JSON.parse(valores) : {}
    } catch {
      notify('Los valores deben ser un objeto JSON válido', 'error')
      return
    }
    if (typeof parsed !== 'object' || parsed === null || Array.isArray(parsed)) {
      notify('Los valores deben ser un objeto JSON, no una lista', 'error')
      return
    }

    ocupado = true
    try {
      await api.registrarResultado(registrando, { valores: parsed, observacion })
      notify('Resultado registrado y médico notificado')
      registrando = null
      valores = ''
      observacion = ''
      await cargar()
    } catch (e) {
      fail(e)
    } finally {
      ocupado = false
    }
  }

  async function validar(solicitud) {
    ocupado = true
    try {
      await api.validarResultado(solicitud.id)
      notify(`Resultado de ${solicitud.codigo} validado`)
      await cargar()
    } catch (e) {
      fail(e)
    } finally {
      ocupado = false
    }
  }
</script>

{#if error}
  <div class="alert error">{error}</div>
{/if}

<div class="card">
  <div class="card-head">
    <div>
      <h2>Por registrar resultado</h2>
      <p>Solicitudes en ejecución. Al guardar, el médico solicitante recibe una notificación.</p>
    </div>
    <div class="row">
      <span class="badge neutral">{enEjecucion.length} en ejecución</span>
      <button class="btn ghost" onclick={cargar} disabled={cargando}>Refrescar</button>
    </div>
  </div>

  {#if cargando}
    <p class="empty">Cargando…</p>
  {:else if enEjecucion.length === 0}
    <p class="empty">No hay exámenes en ejecución.</p>
  {:else}
    <table>
      <thead>
        <tr>
          <th>Código</th>
          <th>Paciente</th>
          <th>Examen</th>
          <th>Prioridad</th>
          <th>Estado</th>
          <th></th>
        </tr>
      </thead>
      <tbody>
        {#each enEjecucion as solicitud (solicitud.id)}
          <tr>
            <td class="mono">{solicitud.codigo}</td>
            <td>{solicitud.paciente_nombre}</td>
            <td>{solicitud.tipo_examen_nombre}</td>
            <td><Badge label={prioridadLabel(solicitud.prioridad)} tone={prioridadTone(solicitud.prioridad)} /></td>
            <td><Badge label={estadoLabel(solicitud.estado)} tone={estadoTone(solicitud.estado)} /></td>
            <td>
              <div class="row" style="justify-content: flex-end">
                {#if can('resultados:registrar')}
                  <button
                    class="btn primary sm"
                    onclick={() => {
                      registrando = registrando === solicitud.id ? null : solicitud.id
                      valores = ''
                      observacion = ''
                    }}
                    disabled={ocupado}
                  >
                    {registrando === solicitud.id ? 'Cerrar' : 'Registrar resultado'}
                  </button>
                {/if}
                <button class="btn ghost sm" onclick={() => navigate(`/solicitudes/${solicitud.id}`)}>Ver</button>
              </div>
            </td>
          </tr>

          {#if registrando === solicitud.id}
            <tr>
              <td colspan="6">
                <form onsubmit={guardar} class="form-grid" style="padding: 8px 0">
                  <label class="field">
                    <span>Valores (JSON)</span>
                    <textarea bind:value={valores} placeholder={PLACEHOLDER}></textarea>
                  </label>
                  <label class="field">
                    <span>Observación</span>
                    <input bind:value={observacion} />
                  </label>
                  <div class="field">
                    <span>&nbsp;</span>
                    <button class="btn primary" type="submit" disabled={ocupado}>Guardar resultado</button>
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

<div class="card">
  <div class="card-head">
    <div>
      <h2>Por validar</h2>
      <p>
        La validación médica no sobrescribe una firma anterior: si dos médicos validan, se conserva
        la primera.
      </p>
    </div>
    <span class="badge neutral">{porValidar.length} registrados</span>
  </div>

  {#if cargando}
    <p class="empty">Cargando…</p>
  {:else if porValidar.length === 0}
    <p class="empty">No hay resultados pendientes de validación.</p>
  {:else}
    <table>
      <thead>
        <tr>
          <th>Código</th>
          <th>Paciente</th>
          <th>Examen</th>
          <th>Registrado</th>
          <th></th>
        </tr>
      </thead>
      <tbody>
        {#each porValidar as solicitud (solicitud.id)}
          <tr>
            <td class="mono">{solicitud.codigo}</td>
            <td>{solicitud.paciente_nombre}</td>
            <td>{solicitud.tipo_examen_nombre}</td>
            <td class="muted small">{fecha(solicitud.fecha_resultado)}</td>
            <td>
              <div class="row" style="justify-content: flex-end">
                {#if can('resultados:validar')}
                  <button class="btn ok sm" onclick={() => validar(solicitud)} disabled={ocupado}>Validar</button>
                {/if}
                <button class="btn ghost sm" onclick={() => navigate(`/solicitudes/${solicitud.id}`)}>Ver</button>
              </div>
            </td>
          </tr>
        {/each}
      </tbody>
    </table>
  {/if}
</div>
