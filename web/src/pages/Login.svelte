<script>
  import { api } from '../lib/api.js'
  import { session } from '../lib/session.svelte.js'
  import { navigate } from '../lib/router.svelte.js'

  const CUENTAS = [
    { rol: 'Dirección', email: 'direccion@clinica.test' },
    { rol: 'Médico', email: 'medico@clinica.test' },
    { rol: 'Laboratorio', email: 'laboratorio@clinica.test' },
    { rol: 'Recepción', email: 'recepcion@clinica.test' },
  ]

  let email = $state('direccion@clinica.test')
  let password = $state('demo1234')
  let cargando = $state(false)
  let error = $state('')

  async function entrar(evento) {
    evento.preventDefault()
    error = ''
    cargando = true
    try {
      session.user = await api.login(email, password)
      navigate('/panel')
    } catch (e) {
      error = e.message
    } finally {
      cargando = false
    }
  }
</script>

<div class="login-wrap">
  <form class="login-card" onsubmit={entrar}>
    <div class="brand">
      <div class="brand-mark">SP</div>
      <div>
        <strong>Clínica San Pedro</strong>
        <small>Gestión de exámenes de laboratorio</small>
      </div>
    </div>

    <div class="field">
      <span>Correo</span>
      <input type="email" bind:value={email} autocomplete="username" required />
    </div>

    <div class="field">
      <span>Contraseña</span>
      <input type="password" bind:value={password} autocomplete="current-password" required />
    </div>

    {#if error}
      <div class="alert error">{error}</div>
    {/if}

    <button class="btn primary" type="submit" disabled={cargando}>
      {cargando ? 'Ingresando…' : 'Ingresar'}
    </button>

    <div>
      <p class="muted small" style="margin-bottom: 8px">Cuentas de demostración</p>
      <div class="accounts">
        {#each CUENTAS as cuenta (cuenta.email)}
          <button
            type="button"
            class="account"
            onclick={() => {
              email = cuenta.email
              password = 'demo1234'
            }}
          >
            <strong>{cuenta.rol}</strong>
            {cuenta.email}
          </button>
        {/each}
      </div>
    </div>
  </form>
</div>
