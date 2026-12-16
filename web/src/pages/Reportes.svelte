<script>
  import { onMount } from 'svelte'
  import { api } from '../lib/api.js'
  import { fail } from '../lib/toast.svelte.js'
  import { estadoLabel, fechaCorta, hoyISO, inicioDeMesISO, numero } from '../lib/format.js'
  import IndicadoresTabla from '../lib/components/IndicadoresTabla.svelte'
  import Badge from '../lib/components/Badge.svelte'

  let desde = $state(inicioDeMesISO())
  let hasta = $state(hoyISO())
  let escenario = $state('real')
  let reporte = $state(null)
  let cargando = $state(true)
  let error = $state('')

  async function cargar() {
    cargando = true
    error = ''
    try {
      reporte = await api.reporte({ desde, hasta, escenario })
    } catch (e) {
      error = e.message
      fail(e)
    } finally {
      cargando = false
    }
  }

  onMount(cargar)

  const conDatos = $derived((reporte?.indicadores ?? []).filter((i) => i.calculado !== null))
  const cumplen = $derived(conDatos.filter((i) => i.cumple_meta).length)
  const mejoran = $derived(
    conDatos.filter((i) =>
      i.sentido === 'higher_is_better' ? i.calculado >= i.base : i.calculado <= i.base,
    ).length,
  )
  const aprobaciones = $derived(reporte?.aprobaciones)
  const productividad = $derived(reporte?.productividad ?? [])
</script>

<div class="card">
  <div class="card-head">
    <div>
      <h2>Periodo del reporte</h2>
      <p>El rango es semiabierto: dos meses contiguos nunca comparten una solicitud.</p>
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
        {cargando ? 'Calculando…' : 'Generar reporte'}
      </button>
    </div>
  </div>

  {#if escenario === 'simulated'}
    <div class="alert warn">
      Reporte del escenario <strong>simulado</strong>: datos generados con semilla fija, etiquetados
      y aislados de la operación real.
    </div>
  {/if}

  {#if error}
    <div class="alert error">{error}</div>
  {/if}
</div>

{#if reporte}
  <div class="grid cols-auto">
    <div class="metric">
      <span>Indicadores con datos</span>
      <strong>{conDatos.length}/{reporte.indicadores.length}</strong>
    </div>
    <div class="metric {cumplen === conDatos.length && conDatos.length > 0 ? 'ok' : 'warn'}">
      <span>Cumplen la meta</span>
      <strong>{cumplen}</strong>
    </div>
    <div class="metric {mejoran === conDatos.length && conDatos.length > 0 ? 'ok' : 'warn'}">
      <span>Mejoran la línea base</span>
      <strong>{mejoran}</strong>
    </div>
    <div class="metric">
      <span>Solicitudes del periodo</span>
      <strong>{reporte.volumen.solicitudes}</strong>
    </div>
  </div>

  <IndicadoresTabla
    indicadores={reporte.indicadores}
    titulo="Línea base, meta y valor calculado"
    subtitulo={`${fechaCorta(reporte.desde)} — ${fechaCorta(reporte.hasta)} · escenario ${reporte.escenario}`}
  />

  <div class="split">
    <div class="card">
      <div class="card-head">
        <div>
          <h2>Decisiones del periodo</h2>
          <p>Las tasas se calculan sobre el total de decisiones registradas.</p>
        </div>
      </div>
      <table>
        <tbody>
          <tr><td>Decisiones registradas</td><td class="num"><strong>{aprobaciones.total}</strong></td></tr>
          <tr><td>Aprobadas</td><td class="num">{aprobaciones.aprobadas}</td></tr>
          <tr><td>Observadas</td><td class="num">{aprobaciones.observadas}</td></tr>
          <tr><td>Rechazadas</td><td class="num">{aprobaciones.rechazadas}</td></tr>
          <tr>
            <td>Tasa de observación</td>
            <td class="num">{numero(aprobaciones.tasa_observacion_pct, '%')}</td>
          </tr>
          <tr>
            <td>Tasa de rechazo</td>
            <td class="num">{numero(aprobaciones.tasa_rechazo_pct, '%')}</td>
          </tr>
          <tr>
            <td>Tiempo promedio de aprobación</td>
            <td class="num">
              {numero(aprobaciones.tiempo_promedio_horas, 'h')}
              <div class="tl-meta">sobre {aprobaciones.con_tiempo_de_aprobacion} solicitudes</div>
            </td>
          </tr>
        </tbody>
      </table>
    </div>

    <div class="card">
      <div class="card-head">
        <div>
          <h2>Estado de las solicitudes</h2>
          <p>Distribución del periodo por estado actual.</p>
        </div>
      </div>
      <table>
        <tbody>
          {#each Object.entries(reporte.por_estado ?? {}) as [clave, cantidad] (clave)}
            <tr>
              <td>{estadoLabel(clave)}</td>
              <td class="num">{cantidad}</td>
            </tr>
          {/each}
        </tbody>
      </table>
    </div>
  </div>

  <div class="card">
    <div class="card-head">
      <div>
        <h2>Productividad por usuario</h2>
        <p>Resultados registrados y actividades completadas dentro del periodo.</p>
      </div>
      <Badge label={`${productividad.length} usuarios con actividad`} tone="neutral" />
    </div>

    {#if productividad.length === 0}
      <p class="empty">Sin actividad registrada en el periodo.</p>
    {:else}
      <table>
        <thead>
          <tr>
            <th>Usuario</th>
            <th>Rol</th>
            <th class="num">Resultados registrados</th>
            <th class="num">Actividades completadas</th>
          </tr>
        </thead>
        <tbody>
          {#each productividad as fila (fila.usuario_id)}
            <tr>
              <td>{fila.nombre}</td>
              <td class="muted small">{fila.rol}</td>
              <td class="num">{fila.resultados_registrados}</td>
              <td class="num">{fila.actividades_completadas}</td>
            </tr>
          {/each}
        </tbody>
      </table>
    {/if}
  </div>
{/if}
