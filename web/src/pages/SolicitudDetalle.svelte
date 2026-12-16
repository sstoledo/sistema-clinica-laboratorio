<script>
  import { api } from '../lib/api.js'
  import { can } from '../lib/session.svelte.js'
  import { navigate } from '../lib/router.svelte.js'
  import { notify, fail } from '../lib/toast.svelte.js'
  import { estadoLabel, estadoTone, fecha, prioridadLabel, prioridadTone, motivoLabel } from '../lib/format.js'
  import Badge from '../lib/components/Badge.svelte'
  import Timeline from '../lib/components/Timeline.svelte'

  let { id } = $props()

  let solicitud = $state(null)
  let timeline = $state([])
  let aprobaciones = $state([])
  let resultado = $state(null)
  let cargando = $state(true)
  let error = $state('')
  let ocupado = $state(false)

  let decision = $state('approved')
  let motivo = $state('')
  let comentario = $state('')
  let valores = $state('')
  let observacion = $state('')
  const PLACEHOLDER = '{"hemoglobina": 14.2, "hematocrito": 42.1}'

  async function cargar(solicitudID) {
    cargando = true
    error = ''
    try {
      const data = await api.solicitud(solicitudID)
      solicitud = data.solicitud
      timeline = data.timeline ?? []
      aprobaciones = data.aprobaciones ?? []
      try {
        resultado = await api.resultado(solicitudID)
      } catch (e) {
        if (e.status !== 404) throw e
        resultado = null
      }
    } catch (e) {
      error = e.message
    } finally {
      cargando = false
    }
  }

  $effect(() => {
    if (id) cargar(id)
  })

  async function mover(estado, texto) {
    ocupado = true
    try {
      await api.cambiarEstado(id, estado)
      notify(`Solicitud ${texto}`)
      await cargar(id)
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
      await api.decidir(id, { decision, motivo_codigo: motivo, comentario })
      notify('Decisión registrada')
      motivo = ''
      comentario = ''
      decision = 'approved'
      await cargar(id)
    } catch (e) {
      fail(e)
    } finally {
      ocupado = false
    }
  }

  async function registrarResultado(evento) {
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
      await api.registrarResultado(id, { valores: parsed, observacion })
      notify('Resultado registrado y médico notificado')
      valores = ''
      observacion = ''
      await cargar(id)
    } catch (e) {
      fail(e)
    } finally {
      ocupado = false
    }
  }

  async function validar() {
    ocupado = true
    try {
      await api.validarResultado(id)
      notify('Resultado validado')
      await cargar(id)
    } catch (e) {
      fail(e)
    } finally {
      ocupado = false
    }
  }

  const puedeFlujo = $derived(can('aprobaciones:crear'))
  const puedeRegistrar = $derived(can('resultados:registrar'))
  const puedeValidar = $derived(can('resultados:validar'))

  const valoresLegibles = $derived.by(() => {
    if (!resultado?.valores) return []
    try {
      return Object.entries(JSON.parse(resultado.valores))
    } catch {
      return []
    }
  })

  const motivoRequerido = $derived(decision === 'observed' || decision === 'rejected')
</script>

{#if cargando}
  <p class="empty">Cargando solicitud…</p>
{:else if error}
  <div class="alert error">{error}</div>
{:else if solicitud}
  <div class="card">
    <div class="card-head">
      <div>
        <h2 class="mono">{solicitud.codigo}</h2>
        <p>{solicitud.tipo_examen_nombre} · {solicitud.paciente_nombre}</p>
      </div>
      <div class="row">
        <Badge label={prioridadLabel(solicitud.prioridad)} tone={prioridadTone(solicitud.prioridad)} />
        <Badge label={estadoLabel(solicitud.estado)} tone={estadoTone(solicitud.estado)} />
        <button class="btn ghost sm" onclick={() => navigate('/solicitudes')}>Volver</button>
      </div>
    </div>

    <dl class="kv">
      <dt>Paciente</dt>
      <dd>{solicitud.paciente_nombre}</dd>
      <dt>Médico solicitante</dt>
      <dd>{solicitud.medico_nombre}</dd>
      <dt>Examen</dt>
      <dd>{solicitud.tipo_examen_nombre} ({solicitud.tipo_examen_codigo})</dd>
      <dt>SLA aplicable</dt>
      <dd>{solicitud.sla_horas_aplicable} h · congelado al crear la solicitud</dd>
      <dt>Solicitada</dt>
      <dd>{fecha(solicitud.fecha_solicitud)}</dd>
      <dt>Aprobada</dt>
      <dd>{fecha(solicitud.fecha_aprobacion)}</dd>
      <dt>Resultado</dt>
      <dd>{fecha(solicitud.fecha_resultado)}</dd>
      <dt>Entregada</dt>
      <dd>{fecha(solicitud.fecha_entrega)}</dd>
      <dt>Observaciones</dt>
      <dd>{solicitud.observaciones || '—'}</dd>
      <dt>Escenario</dt>
      <dd>{solicitud.escenario === 'simulated' ? 'Simulado' : 'Real'}</dd>
      {#if solicitud.repeticion_de}
        <dt>Repetición de</dt>
        <dd class="mono">{solicitud.repeticion_de}</dd>
      {/if}
    </dl>
  </div>

  {#if puedeFlujo && ['pending', 'observed', 'approved', 'result_recorded'].includes(solicitud.estado)}
    <div class="card">
      <div class="card-head">
        <div>
          <h2>Avanzar el proceso</h2>
          <p>Solo se ofrecen los movimientos que la máquina de estados permite desde el estado actual.</p>
        </div>
      </div>
      <div class="row">
        {#if solicitud.estado === 'pending'}
          <button class="btn primary" onclick={() => mover('in_review', 'en revisión')} disabled={ocupado}>
            Iniciar revisión
          </button>
        {:else if solicitud.estado === 'observed'}
          <button class="btn primary" onclick={() => mover('in_review', 'reenviada a revisión')} disabled={ocupado}>
            Reenviar a revisión
          </button>
        {:else if solicitud.estado === 'approved'}
          <button class="btn primary" onclick={() => mover('in_progress', 'en ejecución')} disabled={ocupado}>
            Iniciar ejecución del examen
          </button>
        {:else if solicitud.estado === 'result_recorded' && resultado?.validado_en}
          <button class="btn ok" onclick={() => mover('delivered', 'entregada')} disabled={ocupado}>
            Registrar entrega al paciente
          </button>
        {/if}

        {#if ['pending', 'in_review', 'observed', 'approved', 'in_progress'].includes(solicitud.estado)}
          <button class="btn danger" onclick={() => mover('cancelled', 'cancelada')} disabled={ocupado}>
            Cancelar solicitud
          </button>
        {/if}
      </div>
    </div>
  {/if}

  {#if puedeFlujo && solicitud.estado === 'in_review'}
    <form class="card" onsubmit={decidir}>
      <div class="card-head">
        <div>
          <h2>Decisión de aprobación</h2>
          <p>{motivoRequerido ? 'Seleccione el motivo obligatorio para esta decisión.' : 'El motivo es opcional al aprobar.'}</p>
        </div>
      </div>
      <div class="form-grid">
        <label class="field">
          <span>Decisión</span>
          <select bind:value={decision}>
            <option value="approved">Aprobar</option>
            <option value="observed">Observar</option>
            <option value="rejected">Rechazar</option>
          </select>
        </label>
        <label class="field">
          <span>Motivo {motivoRequerido ? '(obligatorio)' : '(opcional)'}</span>
          <select bind:value={motivo} required={motivoRequerido}>
            <option value="">Sin motivo específico</option>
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
          <button class="btn primary" type="submit" disabled={ocupado}>Registrar decisión</button>
        </div>
      </div>
    </form>
  {/if}

  {#if puedeRegistrar && solicitud.estado === 'in_progress'}
    <form class="card" onsubmit={registrarResultado}>
      <div class="card-head">
        <div>
          <h2>Registrar resultado</h2>
          <p>Al guardar, la solicitud pasa a «Resultado registrado» y el médico recibe una notificación.</p>
        </div>
      </div>
      <div class="form-grid">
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
      </div>
    </form>
  {/if}

  <div class="split">
    <div class="card">
      <div class="card-head">
        <div>
          <h2>Trazabilidad</h2>
          <p>Todo cambio de estado queda registrado con su actor y su momento.</p>
        </div>
      </div>
      <Timeline eventos={timeline} />
    </div>

    <div>
      {#if resultado}
        <div class="card" style="margin-bottom: 18px">
          <div class="card-head">
            <div>
              <h2>Resultado</h2>
              <p>
                Registrado por {resultado.laboratorista} el {fecha(resultado.registrado_en)}
              </p>
            </div>
            {#if resultado.validado_en}
              <span class="badge ok">Validado</span>
            {:else}
              <span class="badge warn">Sin validar</span>
            {/if}
          </div>

          {#if valoresLegibles.length > 0}
            <table>
              <thead>
                <tr><th>Variable</th><th class="num">Valor</th></tr>
              </thead>
              <tbody>
                {#each valoresLegibles as [clave, valor] (clave)}
                  <tr>
                    <td class="mono">{clave}</td>
                    <td class="num">{valor}</td>
                  </tr>
                {/each}
              </tbody>
            </table>
          {:else}
            <p class="empty">Sin valores registrados.</p>
          {/if}

          {#if resultado.observacion}
            <p class="muted small" style="margin-top: 10px">{resultado.observacion}</p>
          {/if}

          {#if resultado.validado_en}
            <p class="tl-meta" style="margin-top: 10px">
              Validado por {resultado.validado_por_nombre} el {fecha(resultado.validado_en)}
            </p>
          {:else if puedeValidar && solicitud.estado === 'result_recorded'}
            <button class="btn ok" style="margin-top: 12px" onclick={validar} disabled={ocupado}>
              Validar resultado
            </button>
          {/if}
        </div>
      {/if}

      <div class="card">
        <div class="card-head">
          <div>
            <h2>Aprobaciones</h2>
            <p>Decisiones registradas sobre esta solicitud.</p>
          </div>
        </div>
        {#if aprobaciones.length === 0}
          <p class="empty">Aún no hay decisiones.</p>
        {:else}
          <table>
            <thead>
              <tr>
                <th>Decisión</th>
                <th>Aprobador</th>
                <th>Fecha</th>
              </tr>
            </thead>
            <tbody>
              {#each aprobaciones as aprobacion (aprobacion.id)}
                <tr>
                  <td>
                    <Badge label={estadoLabel(aprobacion.decision)} tone={estadoTone(aprobacion.decision)} />
                    {#if aprobacion.motivo_codigo}
                      <div class="tl-meta">{motivoLabel(aprobacion.motivo_codigo)}</div>
                    {/if}
                    {#if aprobacion.comentario}
                      <div class="tl-meta">{aprobacion.comentario}</div>
                    {/if}
                  </td>
                  <td class="small">{aprobacion.aprobador}</td>
                  <td class="muted small">{fecha(aprobacion.creado_en)}</td>
                </tr>
              {/each}
            </tbody>
          </table>
        {/if}
      </div>
    </div>
  </div>
{/if}
