<script>
  import { api } from '../lib/api.js'
  import { fail, notify } from '../lib/toast.svelte.js'
  import { fechaCorta, numero } from '../lib/format.js'
  import IndicadoresTabla from '../lib/components/IndicadoresTabla.svelte'

  let semilla = $state(42)
  let n = $state(200)
  let dias = $state(30)
  let desde = $state(new Date().toISOString().slice(0, 8) + '01')

  let resultado = $state(null)
  let generando = $state(false)
  let error = $state('')

  async function generar() {
    generando = true
    error = ''
    try {
      resultado = await api.simular({
        semilla: Number(semilla),
        n: Number(n),
        dias: Number(dias),
        desde,
      })
      notify('Escenario simulado generado')
    } catch (e) {
      error = e.message
      fail(e)
    } finally {
      generando = false
    }
  }

  const conDatos = $derived((resultado?.reporte?.indicadores ?? []).filter((i) => i.calculado !== null))
  const cumplen = $derived(conDatos.filter((i) => i.cumple_meta).length)
  const mejoran = $derived(
    conDatos.filter((i) =>
      i.sentido === 'higher_is_better' ? i.calculado >= i.base : i.calculado <= i.base,
    ).length,
  )
</script>

<div class="card">
  <div class="card-head">
    <div>
      <h2>Generar escenario del proceso mejorado</h2>
      <p>
        El sistema genera la operación que tendría el proceso rediseñado y la mide con el mismo motor
        que mide la realidad. La semilla fija hace el resultado repetible: la misma semilla produce
        el mismo escenario.
      </p>
    </div>
    <button class="btn primary" onclick={generar} disabled={generando}>
      {generando ? 'Generando…' : 'Generar escenario'}
    </button>
  </div>

  <div class="form-grid">
    <label class="field">
      <span>Semilla</span>
      <input type="number" bind:value={semilla} min="1" />
    </label>
    <label class="field">
      <span>Solicitudes</span>
      <input type="number" bind:value={n} min="1" max="5000" />
    </label>
    <label class="field">
      <span>Días del escenario</span>
      <input type="number" bind:value={dias} min="1" max="366" />
    </label>
    <label class="field">
      <span>Desde</span>
      <input type="date" bind:value={desde} />
    </label>
  </div>

  <div class="alert info" style="margin-top: 14px">
    El escenario generado se etiqueta como <strong>simulado</strong> y se reemplaza por completo
    cada vez que se vuelve a generar. Las solicitudes reales no se tocan: el reporte real jamás lo
    incluye.
  </div>

  {#if error}
    <div class="alert error" style="margin-top: 12px">{error}</div>
  {/if}
</div>

{#if resultado}
  <div class="grid cols-auto">
    <div class="metric">
      <span>Solicitudes generadas</span>
      <strong>{resultado.resumen.solicitudes}</strong>
    </div>
    <div class="metric">
      <span>Con resultado</span>
      <strong>{resultado.resumen.con_resultado}</strong>
    </div>
    <div class="metric">
      <span>Entregadas</span>
      <strong>{resultado.resumen.entregadas}</strong>
    </div>
    <div class="metric">
      <span>Resultados validados</span>
      <strong>{resultado.resumen.resultados_validados}</strong>
    </div>
    <div class="metric">
      <span>Notificaciones creadas</span>
      <strong>{resultado.resumen.notificaciones_creadas}</strong>
    </div>
    <div class="metric">
      <span>Canceladas / rechazadas</span>
      <strong>{resultado.resumen.canceladas} / {resultado.resumen.rechazadas}</strong>
    </div>
  </div>

  <div class="card">
    <div class="card-head">
      <div>
        <h2>Veredicto del escenario</h2>
        <p>
          Semilla {resultado.resumen.semilla} ·
          {fechaCorta(resultado.resumen.desde)} — {fechaCorta(resultado.resumen.hasta)} ·
          escenario {resultado.resumen.escenario === 'simulated' ? 'simulado' : 'real'}
        </p>
      </div>
      <div class="row">
        <span class="badge {cumplen === conDatos.length ? 'ok' : 'warn'}">
          {cumplen}/{conDatos.length} cumplen meta
        </span>
        <span class="badge {mejoran === conDatos.length ? 'ok' : 'warn'}">
          {mejoran}/{conDatos.length} mejoran la base
        </span>
      </div>
    </div>

    <table>
      <thead>
        <tr>
          <th>Indicador</th>
          <th class="num">Línea base</th>
          <th class="num">Meta</th>
          <th class="num">Calculado</th>
          <th>Veredicto</th>
        </tr>
      </thead>
      <tbody>
        {#each resultado.reporte.indicadores as indicador (indicador.indicador)}
          <tr>
            <td>
              <strong>{indicador.nombre}</strong>
              <div class="definition">{indicador.definicion}</div>
            </td>
            <td class="num">{numero(indicador.base, indicador.unidad)}</td>
            <td class="num">{numero(indicador.meta, indicador.unidad)}</td>
            <td class="num"><strong>{numero(indicador.calculado, indicador.unidad)}</strong></td>
            <td>
              {#if indicador.calculado === null}
                <span class="badge neutral">Sin datos</span>
              {:else if indicador.cumple_meta}
                <span class="badge ok">Cumple meta</span>
              {:else}
                <span class="badge warn">No cumple</span>
              {/if}
            </td>
          </tr>
        {/each}
      </tbody>
    </table>
  </div>

  <IndicadoresTabla
    indicadores={resultado.reporte.indicadores}
    titulo="Detalle con muestra y definición"
    subtitulo="Cada indicador declara sobre cuántos registros se calculó."
  />
{/if}
