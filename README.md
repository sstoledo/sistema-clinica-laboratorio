# Sistema de gestión de exámenes de laboratorio — Clínica San Pedro

Aplicación web para digitalizar el proceso de solicitud, ejecución y entrega de exámenes de laboratorio. Registra la trazabilidad completa y calcula indicadores de desempeño (línea base vs. meta vs. valor calculado) a partir de los propios registros, incluyendo un escenario del proceso mejorado, simulado y determinista, para demostrar la mejora del proceso.

## Módulos

- Usuarios (registro/autenticación por sesión y roles RBAC)
- Procesos y etapas
- Actividades (responsable y fecha límite)
- Solicitudes y seguimiento por estado
- Aprobaciones (aprobar / observar / rechazar)
- Resultados y validación
- Indicadores, reportes y panel de control
- Simulador de mejoras (escenario del proceso mejorado, aislado de los datos reales)

## Stack

- **Backend:** Go (`net/http`, `sqlx`, SQLite con `modernc.org/sqlite`, driver Go puro — no requiere CGO/gcc)
- **Frontend:** Svelte 5 + Vite

## Requisitos

- [Go](https://go.dev/dl/) **1.26+** (ver `api/go.mod`)
- [Node.js](https://nodejs.org/) **20+**
- `pnpm` (recomendado, hay `pnpm-lock.yaml`) o `npm`

> En Windows no se necesita gcc: el driver de SQLite es Go puro.

## Cómo ejecutar (desarrollo)

Se levantan dos procesos: la API y el frontend.

### 1. API (terminal 1)

```bash
cd api
go run ./cmd/api
```

La API queda en `http://localhost:8080`. En el primer arranque crea la base de datos (`clinica.db` por defecto, en la carpeta `api/`), aplica migraciones y carga datos de referencia (roles, proceso, tipos de examen, SLA y líneas base).

### 2. Frontend (terminal 2)

```bash
cd web
pnpm install
pnpm dev
```

(o con npm: `npm install` y `npm run dev`)

El frontend queda en `http://localhost:5173` y hace proxy de `/api` hacia `http://localhost:8080`.

### 3. Abrir la aplicación

Ir a **http://localhost:5173** e iniciar sesión con una cuenta demo:

| Rol | Correo | Contraseña |
| --- | --- | --- |
| Dirección | `direccion@clinica.test` | `demo1234` |
| Médico | `medico@clinica.test` | `demo1234` |
| Laboratorio | `laboratorio@clinica.test` | `demo1234` |
| Recepción | `recepcion@clinica.test` | `demo1234` |

## Configuración (opcional)

La API se configura por variables de entorno (todos tienen valor por defecto):

| Variable | Default | Descripción |
| --- | --- | --- |
| `API_ADDR` | `:8080` | Dirección de escucha de la API |
| `DB_PATH` | `clinica.db` | Ruta del archivo SQLite |
| `CORS_ORIGIN` | `http://localhost:5173` | Origen permitido para el navegador |
| `SESSION_TTL` | `8h` | Duración de la sesión |
| `COOKIE_SECURE` | `false` | `true` solo detrás de HTTPS |

Ejemplo en PowerShell (Windows):

```powershell
$env:DB_PATH="clinica.db"
go run ./cmd/api
```

Ejemplo en bash (Linux/macOS):

```bash
DB_PATH=clinica.db go run ./cmd/api
```

## Pruebas

```bash
cd api
go test ./...
```

## Notas

- El escenario simulado (`Simulador de mejoras`) genera datos etiquetados `simulated` con semilla fija; no modifica los datos reales y la bandeja/reportes reales lo excluyen. Para un recorrido guiado de demostración, ver `Guion de Demostración.md`.
- El estado del flujo de la solicitud es: `pending → in_review → approved|observed|rejected → in_progress → result_recorded → delivered` (y `cancelled` donde aplica).
