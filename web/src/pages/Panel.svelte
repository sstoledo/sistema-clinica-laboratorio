<script>
  import { onMount } from 'svelte'
  import { api } from '../lib/api.js'
  import { fail } from '../lib/toast.svelte.js'
  import { navigate } from '../lib/router.svelte.js'
  import { estadoLabel, estadoTone, fecha, fechaCorta, hoyISO, inicioDeMesISO, prioridadLabel, prioridadTone } from '../lib/format.js'
  import Badge from '../lib/components/Badge.svelte'
  import IndicadoresTabla from '../lib/components/IndicadoresTabla.svelte'

  let desde = $state(inicioDeMesISO())
  let hasta = $state(hoyISO())
  let escenario = $state('real')
  let panel = $state(null)
  let cargando = $state(true)
  let error = $state('')

  async function cargar() {
    cargando = true
    error = ''
    try {
      panel = await api.panel({ desde, hasta, escenario })
    } catch (e) {
      error = e.message
      fail(e)
    } finally {
      cargando = false
    }
  }

  onMount(cargar)

  const volumen = $derived(panel?.reporte?.volumen)
  const totales = $derived(panel?.totales)
</script>

<div class="card">
  <div class="card-head">
    <div>
      <h2>Ventana del panel</h2>
      <p>El reporte cuenta el periodo; la cola de riesgo refleja el estado actual.</p>
    </div>
    <div class="row">
      <div class="field">
        <span>Desde</span>
        <input type="date" bind:value={desde} />
      </div>
      <div class="field">
        <span>Hasta</span>
        <input type="date" bind:value={hasta} />
      </div>
      <div class="field">
        <span>Datos</span>
        <select bind:value={escenario} onchange={cargar}>
          <option value="real">Reales</option>
          <option value="simulated">Simulados</option>
        </select>
      </div>
      <button class="btn primary" onclick={cargar} disabled={cargando}>
        {cargando ? 'Actualizando…' : 'Actualizar'}
      </button>
    </div>
  </div>

  {#if escenario === 'simulated'}
    <div class="alert warn">
      Estás viendo el escenario <strong>simulado</strong>. Son datos generados y etiquetados; no
      representan la operación real de la clínica.
    </div>
  {/if}

  {#if error}
    <div class="alert error">{error}</div>
  {/if}
</div>

{#if panel}
  <div class="grid cols-auto">
    <div class="metric {totales.sla_vencidas > 0 ? 'alert' : 'ok'}">
      <span>SLA vencidas</span>
      <strong>{totales.sla_vencidas}</strong>
    </div>
    <div class="metric {totales.sla_en_riesgo > 0 ? 'warn' : ''}">
      <span>En riesgo (≤ {panel.umbral_horas} h)</span>
      <strong>{totales.sla_en_riesgo}</strong>
    </div>
    <div class="metric {totales.aprobaciones_pendientes > 0 ? 'warn' : ''}">
      <span>Aprobaciones pendientes</span>
      <strong>{totales.aprobaciones_pendientes}</strong>
    </div>
    <div class="metric">
      <span>Resultados sin validar</span>
      <strong>{totales.resultados_sin_validar}</strong>
    </div>
    <div class="metric">
      <span>Por entregar</span>
      <strong>{totales.por_entregar}</strong>
    </div>
    <div class="metric {totales.actividades_vencidas > 0 ? 'warn' : ''}">
      <span>Actividades vencidas</span>
      <strong>{totales.actividades_vencidas}</strong>
    </div>
    <div class="metric">
      <span>Notificaciones sin leer</span>
      <strong>{totales.notificaciones_no_leidas}</strong>
    </div>
  </div>

  <div class="card">
    <div class="card-head">
      <div>
        <h2>Solicitudes en riesgo</h2>
        <p>Ordenadas por horas restantes: lo primero es lo que vence antes.</p>
      </div>
      <span class="badge neutral">{panel.en_riesgo.length} en cola</span>
    </div>

    {#if panel.en_riesgo.length === 0}
      <p class="empty">Ninguna solicitud abierta está cerca de su SLA.</p>
    {:else}
      <table>
        <thead>
          <tr>
            <th>Código</th>
            <th>Paciente</th>
            <th>Prioridad</th>
            <th>Estado</th>
            <th class="num">SLA</th>
            <th class="num">Transcurridas</th>
            <th class="num">Restantes</th>
          </tr>
        </thead>
        <tbody>
          {#each panel.en_riesgo as item (item.id)}
            <tr class="clickable" onclick={() => navigate(`/solicitudes/${item.id}`)}>
              <td class="mono">{item.codigo}</td>
              <td>{item.paciente}</td>
              <td><Badge label={prioridadLabel(item.prioridad)} tone={prioridadTone(item.prioridad)} /></td>
              <td><Badge label={estadoLabel(item.estado)} tone={estadoTone(item.estado)} /></td>
              <td class="num">{item.sla_horas_aplicable} h</td>
              <td class="num">{item.horas_transcurridas.toFixed(1)} h</td>
              <td class="num">
                {#if item.vencida}
                  <span class="badge danger">Vencida {Math.abs(item.horas_restantes).toFixed(1)} h</span>
                {:else}
                  {item.horas_restantes.toFixed(1)} h
                {/if}
              </td>
            </tr>
          {/each}
        </tbody>
      </table>
    {/if}
  </div>

  <div class="split">
    <IndicadoresTabla
      indicadores={panel.reporte.indicadores}
      titulo="Indicadores del periodo"
      subtitulo={`${fechaCorta(panel.reporte.desde)} — ${fechaCorta(panel.reporte.hasta)} · escenario ${panel.reporte.escenario}`}
    />

    <div class="card">
      <div class="card-head">
        <div>
          <h2>Actividades vencidas</h2>
          <p>Compromisos con fecha límite pasada y sin cerrar.</p>
        </div>
      </div>

      {#if panel.actividades_vencidas.length === 0}
        <p class="empty">Ninguna actividad está atrasada.</p>
      {:else}
        <table>
          <thead>
            <tr>
              <th>Actividad</th>
              <th class="num">Retraso</th>
            </tr>
          </thead>
          <tbody>
            {#each panel.actividades_vencidas as actividad (actividad.id)}
              <tr>
                <td>
                  <strong>{actividad.titulo}</strong>
                  <div class="tl-meta">{actividad.responsable} · límite {fechaCorta(actividad.fecha_limite)}</div>
                </td>
                <td class="num">
                  <span class="badge danger">{actividad.horas_retraso.toFixed(1)} h</span>
                </td>
              </tr>
            {/each}
          </tbody>
        </table>
      {/if}
    </div>
  </div>

  <div class="card">
    <div class="card-head">
      <div>
        <h2>Volumen del periodo</h2>
        <p>Todo porcentaje del reporte se calcula sobre estos denominadores.</p>
      </div>
      <span class="badge neutral">Generado {fecha(panel.generado_en)}</span>
    </div>
    <div class="grid cols-auto">
      <div class="metric"><span>Solicitudes</span><strong>{volumen.solicitudes}</strong></div>
      <div class="metric"><span>Con resultado</span><strong>{volumen.con_resultado}</strong></div>
      <div class="metric"><span>Entregadas</span><strong>{volumen.entregadas}</strong></div>
      <div class="metric"><span>Canceladas</span><strong>{volumen.canceladas}</strong></div>
    </div>
  </div>
{/if}
