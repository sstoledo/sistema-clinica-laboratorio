<script>
  import { numero } from '../format.js'

  let { indicadores = [], titulo = 'Indicadores del periodo', subtitulo = '' } = $props()

  // The bar compares the computed value against the largest of base and target,
  // which is the same indicator measured in the same unit, so the lengths mean
  // something. It is a reading aid, never the value itself.
  function ancho(indicador) {
    const techo = Math.max(indicador.base, indicador.meta, indicador.calculado ?? 0)
    if (techo <= 0) return 0
    return Math.min(100, ((indicador.calculado ?? 0) / techo) * 100)
  }

  function mejora(indicador) {
    if (indicador.calculado === null || indicador.calculado === undefined) return null
    return indicador.sentido === 'higher_is_better'
      ? indicador.calculado >= indicador.base
      : indicador.calculado <= indicador.base
  }
</script>

<div class="card">
  <div class="card-head">
    <div>
      <h2>{titulo}</h2>
      {#if subtitulo}<p>{subtitulo}</p>{/if}
    </div>
    <span class="badge info">{indicadores.length} indicadores</span>
  </div>

  {#if indicadores.length === 0}
    <p class="empty">Sin indicadores para el periodo.</p>
  {:else}
    <table>
      <thead>
        <tr>
          <th>Indicador</th>
          <th class="num">Línea base</th>
          <th class="num">Meta</th>
          <th class="num">Calculado</th>
          <th class="num">Muestra</th>
          <th>Escala</th>
          <th>Resultado</th>
        </tr>
      </thead>
      <tbody>
        {#each indicadores as indicador (indicador.indicador)}
          <tr>
            <td>
              <strong>{indicador.nombre}</strong>
              <div class="definition">{indicador.definicion}</div>
              <div class="definition">Fuente: {indicador.fuente}</div>
            </td>
            <td class="num">{numero(indicador.base, indicador.unidad)}</td>
            <td class="num">{numero(indicador.meta, indicador.unidad)}</td>
            <td class="num">
              <strong>{numero(indicador.calculado, indicador.unidad)}</strong>
            </td>
            <td class="num muted">{indicador.muestra}</td>
            <td>
              <div class="bar {indicador.cumple_meta ? 'ok' : 'fail'}">
                <i style="width: {ancho(indicador)}%"></i>
              </div>
            </td>
            <td>
              {#if indicador.calculado === null || indicador.calculado === undefined}
                <span class="badge neutral">Sin datos</span>
              {:else if indicador.cumple_meta}
                <span class="badge ok">Cumple meta</span>
              {:else}
                <span class="badge warn">No cumple</span>
              {/if}
              {#if mejora(indicador) === true}
                <div class="tl-meta">Mejor que la base</div>
              {:else if mejora(indicador) === false}
                <div class="tl-meta">Peor que la base</div>
              {/if}
            </td>
          </tr>
        {/each}
      </tbody>
    </table>
  {/if}
</div>
