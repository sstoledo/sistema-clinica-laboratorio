<script>
  import { onMount } from 'svelte'
  import { api } from '../lib/api.js'
  import { can } from '../lib/session.svelte.js'
  import { navigate } from '../lib/router.svelte.js'
  import { notify, fail } from '../lib/toast.svelte.js'
  import { ESTADOS, estadoLabel, estadoTone, fecha, prioridadLabel, prioridadTone } from '../lib/format.js'
  import Badge from '../lib/components/Badge.svelte'

  let estado = $state('')
  let prioridad = $state('')
  let escenario = $state('real')

  let solicitudes = $state([])
  let pacientes = $state([])
  let tipos = $state([])
  let cargando = $state(true)
  let error = $state('')

  let mostrarSolicitud = $state(false)
  let mostrarPaciente = $state(false)
  let guardando = $state(false)

  let nueva = $state({ paciente_id: '', tipo_examen_id: '', prioridad: 'routine', observaciones: '' })
  let nuevoPaciente = $state({ documento: '', nombre: '', telefono: '' })

  async function cargar() {
    cargando = true
    error = ''
    try {
      const data = await api.solicitudes({ estado, prioridad, escenario, limit: 200 })
      solicitudes = data.solicitudes ?? []
    } catch (e) {
      error = e.message
    } finally {
      cargando = false
    }
  }

  async function cargarCatalogos() {
    try {
      const [p, t] = await Promise.all([api.pacientes(), api.tiposExamen()])
      pacientes = p.pacientes ?? []
      tipos = t.tipos_examen ?? []
    } catch (e) {
      fail(e)
    }
  }

  onMount(() => {
    cargar()
    cargarCatalogos()
  })

  async function crearSolicitud(evento) {
    evento.preventDefault()
    guardando = true
    try {
      const creada = await api.crearSolicitud({
        paciente_id: nueva.paciente_id,
        tipo_examen_id: nueva.tipo_examen_id,
        prioridad: nueva.prioridad,
        observaciones: nueva.observaciones,
      })
      notify(`Solicitud ${creada.codigo} registrada`)
      nueva = { paciente_id: '', tipo_examen_id: '', prioridad: 'routine', observaciones: '' }
      mostrarSolicitud = false
      await cargar()
    } catch (e) {
      fail(e)
    } finally {
      guardando = false
    }
  }

  async function crearPaciente(evento) {
    evento.preventDefault()
    guardando = true
    try {
      const creado = await api.crearPaciente({
        documento: nuevoPaciente.documento,
        nombre: nuevoPaciente.nombre,
        telefono: nuevoPaciente.telefono,
      })
      notify(`Paciente ${creado.nombre} registrado`)
      nuevoPaciente = { documento: '', nombre: '', telefono: '' }
      mostrarPaciente = false
      await cargarCatalogos()
      nueva.paciente_id = creado.id
    } catch (e) {
      fail(e)
    } finally {
      guardando = false
    }
  }
</script>

<div class="card">
  <div class="card-head">
    <div>
      <h2>Bandeja de solicitudes</h2>
      <p>Cada solicitud conserva el SLA que estaba vigente al momento de crearse.</p>
    </div>
    <div class="row">
      {#if can('pacientes:gestionar')}
        <button class="btn ghost" onclick={() => (mostrarPaciente = !mostrarPaciente)}>
          {mostrarPaciente ? 'Cancelar' : 'Nuevo paciente'}
        </button>
      {/if}
      {#if can('solicitudes:crear') && escenario === 'real'}
        <button class="btn primary" onclick={() => (mostrarSolicitud = !mostrarSolicitud)}>
          {mostrarSolicitud ? 'Cancelar' : 'Nueva solicitud'}
        </button>
      {/if}
    </div>
  </div>

  {#if mostrarPaciente}
    <form class="form-grid" onsubmit={crearPaciente} style="margin-bottom: 16px">
      <label class="field">
        <span>Documento</span>
        <input bind:value={nuevoPaciente.documento} required />
      </label>
      <label class="field">
        <span>Nombre completo</span>
        <input bind:value={nuevoPaciente.nombre} required />
      </label>
      <label class="field">
        <span>Teléfono</span>
        <input bind:value={nuevoPaciente.telefono} />
      </label>
      <div class="field">
        <span>&nbsp;</span>
        <button class="btn ok" type="submit" disabled={guardando}>Registrar paciente</button>
      </div>
    </form>
  {/if}

  {#if mostrarSolicitud}
    <form class="form-grid" onsubmit={crearSolicitud} style="margin-bottom: 16px">
      <label class="field">
        <span>Paciente</span>
        <select bind:value={nueva.paciente_id} required>
          <option value="">Selecciona un paciente</option>
          {#each pacientes as paciente (paciente.id)}
            <option value={paciente.id}>{paciente.nombre} · {paciente.documento}</option>
          {/each}
        </select>
      </label>
      <label class="field">
        <span>Tipo de examen</span>
        <select bind:value={nueva.tipo_examen_id} required>
          <option value="">Selecciona un examen</option>
          {#each tipos as tipo (tipo.id)}
            <option value={tipo.id}>{tipo.nombre} ({tipo.codigo})</option>
          {/each}
        </select>
      </label>
      <label class="field">
        <span>Prioridad</span>
        <select bind:value={nueva.prioridad}>
          <option value="routine">Rutina</option>
          <option value="urgent">Urgente</option>
        </select>
      </label>
      <label class="field">
        <span>Observaciones</span>
        <input bind:value={nueva.observaciones} />
      </label>
      <div class="field">
        <span>&nbsp;</span>
        <button class="btn primary" type="submit" disabled={guardando}>Registrar solicitud</button>
      </div>
    </form>
  {/if}

  {#if pacientes.length === 0 && can('solicitudes:crear')}
    <div class="alert info">
      Todavía no hay pacientes registrados. Recepción debe registrar al paciente antes de crear la
      solicitud.
    </div>
  {/if}

  <div class="row" style="margin-bottom: 12px">
    <div class="field">
      <span>Estado</span>
      <select bind:value={estado} onchange={cargar}>
        <option value="">Todos</option>
        {#each Object.entries(ESTADOS) as [clave, etiqueta] (clave)}
          <option value={clave}>{etiqueta}</option>
        {/each}
      </select>
    </div>
    <div class="field">
      <span>Prioridad</span>
      <select bind:value={prioridad} onchange={cargar}>
        <option value="">Todas</option>
        <option value="urgent">Urgente</option>
        <option value="routine">Rutina</option>
      </select>
    </div>
    <div class="field">
      <span>Datos</span>
      <select bind:value={escenario} onchange={cargar}>
        <option value="real">Reales</option>
        <option value="simulated">Simulados</option>
      </select>
    </div>
    <div class="spacer"></div>
    <button class="btn ghost" onclick={cargar} disabled={cargando}>Refrescar</button>
  </div>

  {#if error}
    <div class="alert error">{error}</div>
  {/if}

  {#if cargando}
    <p class="empty">Cargando solicitudes…</p>
  {:else if solicitudes.length === 0}
    <p class="empty">No hay solicitudes con esos filtros.</p>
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
          <th>Médico</th>
        </tr>
      </thead>
      <tbody>
        {#each solicitudes as solicitud (solicitud.id)}
          <tr class="clickable" onclick={() => navigate(`/solicitudes/${solicitud.id}`)}>
            <td class="mono">{solicitud.codigo}</td>
            <td>{solicitud.paciente_nombre}</td>
            <td>
              {solicitud.tipo_examen_nombre}
              <div class="tl-meta">{solicitud.tipo_examen_codigo}</div>
            </td>
            <td><Badge label={prioridadLabel(solicitud.prioridad)} tone={prioridadTone(solicitud.prioridad)} /></td>
            <td><Badge label={estadoLabel(solicitud.estado)} tone={estadoTone(solicitud.estado)} /></td>
            <td class="muted small">{fecha(solicitud.fecha_solicitud)}</td>
            <td class="muted small">{solicitud.medico_nombre}</td>
          </tr>
        {/each}
      </tbody>
    </table>
  {/if}
</div>
