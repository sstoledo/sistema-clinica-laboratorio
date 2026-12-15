-- Schema for the clinical laboratory process system.
-- SQLite dialect. Executed statement by statement by store.Migrate; every
-- statement must be idempotent (CREATE ... IF NOT EXISTS) and end with ';'.

CREATE TABLE IF NOT EXISTS roles (
  id          TEXT PRIMARY KEY,
  nombre      TEXT NOT NULL UNIQUE,
  descripcion TEXT NOT NULL DEFAULT ''
);

CREATE TABLE IF NOT EXISTS rol_permisos (
  rol_id  TEXT NOT NULL REFERENCES roles(id) ON DELETE CASCADE,
  permiso TEXT NOT NULL,
  PRIMARY KEY (rol_id, permiso)
);

CREATE TABLE IF NOT EXISTS usuarios (
  id            TEXT PRIMARY KEY,
  nombre        TEXT NOT NULL,
  email         TEXT NOT NULL UNIQUE,
  password_hash TEXT NOT NULL,
  rol_id        TEXT NOT NULL REFERENCES roles(id),
  activo        INTEGER NOT NULL DEFAULT 1 CHECK (activo IN (0, 1)),
  creado_en     TEXT NOT NULL
);

-- Sessions are stored server side so logout and role changes take effect
-- immediately. Only the SHA-256 of the token is persisted.
CREATE TABLE IF NOT EXISTS sesiones (
  token_hash TEXT PRIMARY KEY,
  usuario_id TEXT NOT NULL REFERENCES usuarios(id) ON DELETE CASCADE,
  creada_en  TEXT NOT NULL,
  expira_en  TEXT NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_sesiones_expira ON sesiones(expira_en);

CREATE TABLE IF NOT EXISTS procesos (
  id            TEXT PRIMARY KEY,
  codigo        TEXT NOT NULL UNIQUE,
  nombre        TEXT NOT NULL,
  descripcion   TEXT NOT NULL DEFAULT '',
  clasificacion TEXT NOT NULL DEFAULT 'clinical',
  objetivo      TEXT NOT NULL DEFAULT '',
  version       INTEGER NOT NULL DEFAULT 1,
  activo        INTEGER NOT NULL DEFAULT 1 CHECK (activo IN (0, 1)),
  creado_en     TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS etapas (
  id                 TEXT PRIMARY KEY,
  proceso_id         TEXT NOT NULL REFERENCES procesos(id) ON DELETE CASCADE,
  orden              INTEGER NOT NULL,
  nombre             TEXT NOT NULL,
  descripcion        TEXT NOT NULL DEFAULT '',
  rol_responsable_id TEXT REFERENCES roles(id),
  sla_horas          INTEGER,
  UNIQUE (proceso_id, orden)
);

CREATE TABLE IF NOT EXISTS pacientes (
  id               TEXT PRIMARY KEY,
  documento        TEXT NOT NULL UNIQUE,
  nombre           TEXT NOT NULL,
  fecha_nacimiento TEXT,
  telefono         TEXT NOT NULL DEFAULT '',
  creado_en        TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS tipos_examen (
  id       TEXT PRIMARY KEY,
  codigo   TEXT NOT NULL UNIQUE,
  nombre   TEXT NOT NULL,
  area     TEXT NOT NULL DEFAULT '',
  activo   INTEGER NOT NULL DEFAULT 1 CHECK (activo IN (0, 1)),
  creado_en TEXT NOT NULL
);

-- Append-only SLA policy. A rule is never updated: a new row with a later
-- vigente_desde supersedes it. Requests freeze the resolved value so past
-- indicators never move when the policy changes.
CREATE TABLE IF NOT EXISTS sla_reglas (
  id             TEXT PRIMARY KEY,
  tipo_examen_id TEXT NOT NULL REFERENCES tipos_examen(id) ON DELETE CASCADE,
  prioridad      TEXT NOT NULL CHECK (prioridad IN ('urgent', 'routine')),
  horas          INTEGER NOT NULL CHECK (horas > 0),
  vigente_desde  TEXT NOT NULL,
  creado_por     TEXT REFERENCES usuarios(id),
  creado_en      TEXT NOT NULL,
  UNIQUE (tipo_examen_id, prioridad, vigente_desde)
);

CREATE INDEX IF NOT EXISTS idx_sla_resolucion
  ON sla_reglas(tipo_examen_id, prioridad, vigente_desde DESC);

CREATE TABLE IF NOT EXISTS solicitudes (
  id                   TEXT PRIMARY KEY,
  codigo               TEXT NOT NULL UNIQUE,
  paciente_id          TEXT NOT NULL REFERENCES pacientes(id),
  medico_id            TEXT NOT NULL REFERENCES usuarios(id),
  tipo_examen_id       TEXT NOT NULL REFERENCES tipos_examen(id),
  prioridad            TEXT NOT NULL CHECK (prioridad IN ('urgent', 'routine')),
  estado               TEXT NOT NULL CHECK (estado IN (
                         'pending', 'in_review', 'approved', 'observed',
                         'rejected', 'in_progress', 'result_recorded',
                         'delivered', 'cancelled')),
  observaciones        TEXT NOT NULL DEFAULT '',
  sla_horas_aplicable  INTEGER NOT NULL,
  sla_regla_id         TEXT REFERENCES sla_reglas(id),
  repeticion_de        TEXT REFERENCES solicitudes(id),
  escenario            TEXT NOT NULL DEFAULT 'real'
                       CHECK (escenario IN ('real', 'simulated')),
  fecha_solicitud      TEXT NOT NULL,
  fecha_aprobacion     TEXT,
  fecha_resultado      TEXT,
  fecha_entrega        TEXT,
  creado_en            TEXT NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_solicitudes_estado ON solicitudes(estado);
CREATE INDEX IF NOT EXISTS idx_solicitudes_fecha ON solicitudes(fecha_solicitud);
CREATE INDEX IF NOT EXISTS idx_solicitudes_examen ON solicitudes(tipo_examen_id);

CREATE TABLE IF NOT EXISTS aprobaciones (
  id             TEXT PRIMARY KEY,
  solicitud_id   TEXT NOT NULL REFERENCES solicitudes(id) ON DELETE CASCADE,
  aprobador_id   TEXT NOT NULL REFERENCES usuarios(id),
  decision       TEXT NOT NULL CHECK (decision IN ('approved', 'observed', 'rejected')),
  motivo_codigo  TEXT NOT NULL DEFAULT '',
  comentario     TEXT NOT NULL DEFAULT '',
  creado_en      TEXT NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_aprobaciones_solicitud ON aprobaciones(solicitud_id);

CREATE TABLE IF NOT EXISTS actividades (
  id             TEXT PRIMARY KEY,
  proceso_id     TEXT REFERENCES procesos(id),
  etapa_id       TEXT REFERENCES etapas(id),
  solicitud_id   TEXT REFERENCES solicitudes(id) ON DELETE CASCADE,
  titulo         TEXT NOT NULL,
  descripcion    TEXT NOT NULL DEFAULT '',
  responsable_id TEXT NOT NULL REFERENCES usuarios(id),
  estado         TEXT NOT NULL DEFAULT 'pending'
                 CHECK (estado IN ('pending', 'in_progress', 'done', 'cancelled')),
  fecha_limite   TEXT,
  fecha_inicio   TEXT,
  fecha_cierre   TEXT,
  creado_en      TEXT NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_actividades_responsable ON actividades(responsable_id, estado);

CREATE TABLE IF NOT EXISTS resultados (
  id              TEXT PRIMARY KEY,
  solicitud_id    TEXT NOT NULL UNIQUE REFERENCES solicitudes(id) ON DELETE CASCADE,
  laboratorista_id TEXT NOT NULL REFERENCES usuarios(id),
  valores         TEXT NOT NULL DEFAULT '{}',
  observacion     TEXT NOT NULL DEFAULT '',
  registrado_en   TEXT NOT NULL,
  validado_por    TEXT REFERENCES usuarios(id),
  validado_en     TEXT
);

CREATE TABLE IF NOT EXISTS notificaciones (
  id             TEXT PRIMARY KEY,
  solicitud_id   TEXT NOT NULL REFERENCES solicitudes(id) ON DELETE CASCADE,
  destinatario_id TEXT NOT NULL REFERENCES usuarios(id),
  canal          TEXT NOT NULL DEFAULT 'app' CHECK (canal IN ('app', 'email')),
  tipo           TEXT NOT NULL DEFAULT 'result_ready',
  enviada_en     TEXT NOT NULL,
  leida_en       TEXT
);

CREATE INDEX IF NOT EXISTS idx_notificaciones_solicitud ON notificaciones(solicitud_id);

-- Single audit trail for state changes and configuration changes. Answers the
-- "no traceability" problem of the AS-IS process.
CREATE TABLE IF NOT EXISTS eventos (
  id              TEXT PRIMARY KEY,
  entidad         TEXT NOT NULL,
  entidad_id      TEXT NOT NULL,
  accion          TEXT NOT NULL,
  actor_id        TEXT REFERENCES usuarios(id),
  estado_anterior TEXT,
  estado_nuevo    TEXT,
  detalle         TEXT NOT NULL DEFAULT '',
  creado_en       TEXT NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_eventos_entidad ON eventos(entidad, entidad_id, creado_en);

-- Baseline and target values from the process definition document. This is the
-- only place where "before" numbers are stored; the "after" is always computed.
CREATE TABLE IF NOT EXISTS indicadores_referencia (
  indicador    TEXT PRIMARY KEY,
  nombre       TEXT NOT NULL,
  unidad       TEXT NOT NULL,
  base_valor   REAL NOT NULL,
  meta_valor   REAL NOT NULL,
  sentido      TEXT NOT NULL CHECK (sentido IN ('lower_is_better', 'higher_is_better')),
  fuente       TEXT NOT NULL DEFAULT ''
);

CREATE TABLE IF NOT EXISTS config (
  clave          TEXT PRIMARY KEY,
  valor          TEXT NOT NULL,
  actualizado_en TEXT NOT NULL
);
