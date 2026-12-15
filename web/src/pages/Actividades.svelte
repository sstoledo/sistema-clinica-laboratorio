<script>
  import { onMount } from 'svelte'
  import { api } from '../lib/api.js'
  import { can } from '../lib/session.svelte.js'
  import { notify, fail } from '../lib/toast.svelte.js'
  import { actividadLabel, actividadTone, ESTADOS_ACTIVIDAD, fecha, fechaCorta } from '../lib/format.js'
  import Badge from '../lib/components/Badge.svelte'

  let actividades = $state([])
  let usuarios = $state([])
  let estado = $state('')
  let cargando = $state(true)
  let error = $state('')
  let ocupado = $state(false)
  let mostrarForm = $state(false)

  let nueva = $state({
    titulo: '',
    descripcion: '',
    responsable_id: '',
    fecha_limite: '',
    estado: 'pending',
  })

  const puedeGestionar = can('actividades:gestionar')

  async function cargar() {
    cargando = true
    error = ''
    try {
      const data = await api.actividades({ estado, limit: 200 })
      actividades = data.actividades ?? []
    } catch (e) {
      error = e.message
    } finally {
      cargando = false
    }
  }

  async function cargarUsuarios() {
    try {
      const data = await api.usuarios()
      usuarios = data.usuarios ?? []
    } catch (e) {
      fail(e)
    }
  }

  onMount(() => {
    cargar()
    cargarUsuarios()
  })

  const nombreResponsable = (id) => usuarios.find((u) => u.id === id)?.nombre ?? id

  function vencida(actividad) {
    if (!actividad.fecha_limite) return false
    if (actividad.estado === 'done' || actividad.estado === 'cancelled') return false
    return new Date(actividad.fecha_limite) < new Date()
  }

  async function crear(evento) {
    evento.preventDefault()
    ocupado = true
    try {
      await api.crearActividad({
        titulo: nueva.titulo,
        descripcion: nueva.descripcion,
        responsable_id: nueva.responsable_id,
        fecha_limite: nueva.fecha_limite,
        estado: nueva.estado,
      })
      notify('Actividad creada')
      nueva = { titulo: '', descripcion: '', responsable_id: '', fecha_limite: '', estado: 'pending' }
      mostrarForm = false
      await cargar()
    } catch (e) {
      fail(e)
    } finally {
      ocupado = false
    }
  }

  async function mover(actividad, nuevoEstado) {
    ocupado = true
    try {
      await api.cambiarActividad(actividad.id, nuevoEstado)
      notify(`Actividad «${actividad.titulo}» → ${actividadLabel(nuevoEstado)}`)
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
      <h2>Actividades del proceso</h2>
      <p>Cada actividad tiene un responsable y una fecha límite; el atraso se mide contra esa fecha.</p>
    </div>
    <div class="row">
      <div class="field">
        <span>Estado</span>
        <select bind:value={estado} onchange={cargar}>
          <option value="">Todas</option>
          {#each Object.entries(ESTADOS_ACTIVIDAD) as [clave, etiqueta] (clave)}
            <option value={clave}>{etiqueta}</option>
          {/each}
        </select>
      </div>
      {#if puedeGestionar}
        <div class="field">
          <span>&nbsp;</span>
          <button class="btn primary" onclick={() => (mostrarForm = !mostrarForm)}>
            {mostrarForm ? 'Cancelar' : 'Nueva actividad'}
          </button>
        </div>
      {/if}
    </div>
  </div>

  {#if mostrarForm && puedeGestionar}
    <form class="form-grid" onsubmit={crear} style="margin-bottom: 16px">
      <label class="field">
        <span>Título</span>
        <input bind:value={nueva.titulo} required />
      </label>
      <label class="field">
        <span>Descripción</span>
        <input bind:value={nueva.descripcion} />
      </label>
      <label class="field">
        <span>Responsable</span>
        <select bind:value={nueva.responsable_id} required>
          <option value="">Selecciona un responsable</option>
          {#each usuarios as usuario (usuario.id)}
            <option value={usuario.id}>{usuario.nombre} · {usuario.rol}</option>
          {/each}
        </select>
      </label>
      <label class="field">
        <span>Fecha límite</span>
        <input type="date" bind:value={nueva.fecha_limite} />
      </label>
      <label class="field">
        <span>Estado inicial</span>
        <select bind:value={nueva.estado}>
          {#each Object.entries(ESTADOS_ACTIVIDAD) as [clave, etiqueta] (clave)}
            <option value={clave}>{etiqueta}</option>
          {/each}
        </select>
      </label>
      <div class="field">
        <span>&nbsp;</span>
        <button class="btn ok" type="submit" disabled={ocupado}>Crear actividad</button>
      </div>
    </form>
  {/if}

  {#if error}
    <div class="alert error">{error}</div>
  {/if}

  {#if cargando}
    <p class="empty">Cargando actividades…</p>
  {:else if actividades.length === 0}
    <p class="empty">No hay actividades registradas.</p>
  {:else}
    <table>
      <thead>
        <tr>
          <th>Actividad</th>
          <th>Responsable</th>
          <th>Fecha límite</th>
          <th>Estado</th>
          <th></th>
        </tr>
      </thead>
      <tbody>
        {#each actividades as actividad (actividad.id)}
          <tr>
            <td>
              <strong>{actividad.titulo}</strong>
              {#if actividad.descripcion}
                <div class="tl-meta">{actividad.descripcion}</div>
              {/if}
            </td>
            <td>{nombreResponsable(actividad.responsable_id)}</td>
            <td>
              {fechaCorta(actividad.fecha_limite)}
              {#if vencida(actividad)}
                <div><span class="badge danger">Vencida</span></div>
              {/if}
            </td>
            <td><Badge label={actividadLabel(actividad.estado)} tone={actividadTone(actividad.estado)} /></td>
            <td>
              {#if puedeGestionar}
                <div class="row" style="justify-content: flex-end">
                  {#if actividad.estado === 'pending'}
                    <button class="btn sm" onclick={() => mover(actividad, 'in_progress')} disabled={ocupado}>
                      Iniciar
                    </button>
                  {/if}
                  {#if actividad.estado === 'in_progress'}
                    <button class="btn ok sm" onclick={() => mover(actividad, 'done')} disabled={ocupado}>
                      Completar
                    </button>
                  {/if}
                  {#if actividad.estado !== 'done' && actividad.estado !== 'cancelled'}
                    <button class="btn danger sm" onclick={() => mover(actividad, 'cancelled')} disabled={ocupado}>
                      Cancelar
                    </button>
                  {/if}
                </div>
              {:else}
                <span class="muted small">{fecha(actividad.creado_en)}</span>
              {/if}
            </td>
          </tr>
        {/each}
      </tbody>
    </table>
  {/if}
</div>
