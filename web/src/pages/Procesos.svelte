<script>
  import { onMount } from 'svelte'
  import { api } from '../lib/api.js'
  import { fail } from '../lib/toast.svelte.js'
  import { rolLabel } from '../lib/format.js'

  let procesos = $state([])
  let cargando = $state(true)
  let error = $state('')
  let abierto = $state(null)
  let etapas = $state([])
  let cargandoEtapas = $state(false)

  async function cargar() {
    cargando = true
    try {
      const data = await api.procesos()
      procesos = data.procesos ?? []
    } catch (e) {
      error = e.message
      fail(e)
    } finally {
      cargando = false
    }
  }

  async function ver(proceso) {
    if (abierto === proceso.id) {
      abierto = null
      return
    }
    abierto = proceso.id
    etapas = []
    cargandoEtapas = true
    try {
      const data = await api.proceso(proceso.id)
      etapas = data.etapas ?? []
    } catch (e) {
      fail(e)
    } finally {
      cargandoEtapas = false
    }
  }

  onMount(cargar)
</script>

<div class="card">
  <div class="card-head">
    <div>
      <h2>Procesos documentados</h2>
      <p>
        El proceso de laboratorio es una fila más del catálogo: registrar, clasificar y documentar no
        es un caso especial.
      </p>
    </div>
    <span class="badge neutral">{procesos.length} procesos</span>
  </div>

  {#if error}
    <div class="alert error">{error}</div>
  {/if}

  {#if cargando}
    <p class="empty">Cargando procesos…</p>
  {:else if procesos.length === 0}
    <p class="empty">No hay procesos registrados.</p>
  {:else}
    <table>
      <thead>
        <tr>
          <th>Código</th>
          <th>Proceso</th>
          <th>Clasificación</th>
          <th class="num">Etapas</th>
          <th class="num">Versión</th>
          <th></th>
        </tr>
      </thead>
      <tbody>
        {#each procesos as proceso (proceso.id)}
          <tr>
            <td class="mono">{proceso.codigo}</td>
            <td>
              <strong>{proceso.nombre}</strong>
              <div class="tl-meta">{proceso.descripcion}</div>
            </td>
            <td class="muted small">{proceso.clasificacion}</td>
            <td class="num">{proceso.total_etapas}</td>
            <td class="num">v{proceso.version}</td>
            <td>
              <div class="row" style="justify-content: flex-end">
                <button class="btn ghost sm" onclick={() => ver(proceso)}>
                  {abierto === proceso.id ? 'Cerrar' : 'Ver etapas'}
                </button>
              </div>
            </td>
          </tr>

          {#if abierto === proceso.id}
            <tr>
              <td colspan="6">
                <div style="padding: 8px 0">
                  <p class="muted small" style="margin-bottom: 8px">
                    Objetivo: {proceso.objetivo || '—'}
                  </p>
                  {#if cargandoEtapas}
                    <p class="empty">Cargando etapas…</p>
                  {:else if etapas.length === 0}
                    <p class="empty">El proceso no tiene etapas documentadas.</p>
                  {:else}
                    <table>
                      <thead>
                        <tr>
                          <th class="num">#</th>
                          <th>Etapa</th>
                          <th>Responsable</th>
                          <th class="num">SLA</th>
                        </tr>
                      </thead>
                      <tbody>
                        {#each etapas as etapa (etapa.id)}
                          <tr>
                            <td class="num">{etapa.orden}</td>
                            <td>
                              <strong>{etapa.nombre}</strong>
                              <div class="tl-meta">{etapa.descripcion}</div>
                            </td>
                            <td class="muted small">{rolLabel(etapa.rol_responsable_id ?? '') || '—'}</td>
                            <td class="num">{etapa.sla_horas ? `${etapa.sla_horas} h` : '—'}</td>
                          </tr>
                        {/each}
                      </tbody>
                    </table>
                  {/if}
                </div>
              </td>
            </tr>
          {/if}
        {/each}
      </tbody>
    </table>
  {/if}
</div>
