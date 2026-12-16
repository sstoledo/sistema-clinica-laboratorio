<script>
  import { estadoLabel, estadoTone, fecha } from '../format.js'

  let { eventos = [] } = $props()

  const ACCIONES = {
    created: 'Solicitud creada',
    state_changed: 'Cambio de estado',
    decision: 'Decisión registrada',
    result_recorded: 'Resultado registrado',
    result_validated: 'Resultado validado',
    migrated: 'Registro migrado',
  }
</script>

{#if eventos.length === 0}
  <p class="empty">Sin eventos registrados.</p>
{:else}
  <div class="timeline">
    {#each eventos as evento (evento.id)}
      <div class="tl-item">
        <div class="tl-dot {evento.estado_nuevo ? estadoTone(evento.estado_nuevo) : 'ok'}"></div>
        <div class="tl-body">
          <strong>{ACCIONES[evento.accion] ?? evento.accion}</strong>
          {#if evento.estado_anterior && evento.estado_nuevo}
            <div class="tl-meta">
              {estadoLabel(evento.estado_anterior)} → {estadoLabel(evento.estado_nuevo)}
            </div>
          {:else if evento.estado_nuevo}
            <div class="tl-meta">{estadoLabel(evento.estado_nuevo)}</div>
          {/if}
          {#if evento.detalle}
            <div class="tl-meta">{evento.detalle}</div>
          {/if}
          <div class="tl-meta">{fecha(evento.creado_en)}</div>
        </div>
      </div>
    {/each}
  </div>
{/if}
