package store

import (
	"fmt"
	"time"
)

// DemoPassword is the password assigned to the bootstrap users when the
// usuarios table is empty. It exists so the demo can log in immediately; real
// deployments create users through the UI.
const DemoPassword = "demo1234"

// Seed loads the reference catalog: roles and permissions, the laboratory
// process with its stages, exam types with their SLA policy, and the baseline
// and target values of the process definition document. Every insert is
// idempotent, so it runs safely on each boot.
func (s *Store) Seed() error {
	now := time.Now().UTC().Format(time.RFC3339)

	roles := []struct {
		id, nombre, descripcion string
		permisos                []string
	}{
		{"role-direccion", "direccion", "Management: indicators, reports and configuration",
			[]string{"indicadores:ver", "reportes:ver", "panel:ver", "usuarios:gestionar",
				"procesos:gestionar", "config:gestionar", "solicitudes:ver"}},
		{"role-medico", "medico", "Physician: creates requests and validates results",
			[]string{"solicitudes:crear", "solicitudes:ver", "resultados:validar",
				"notificaciones:ver", "panel:ver", "actividades:ver"}},
		{"role-laboratorio", "laboratorio", "Laboratory staff: approves requests and records results",
			[]string{"solicitudes:ver", "aprobaciones:crear", "resultados:registrar",
				"actividades:gestionar", "actividades:ver", "panel:ver"}},
		{"role-recepcion", "recepcion", "Reception: registers patients and follows up requests",
			[]string{"pacientes:gestionar", "solicitudes:ver", "panel:ver", "actividades:ver"}},
	}

	for _, r := range roles {
		if _, err := s.db.Exec(
			`INSERT OR IGNORE INTO roles (id, nombre, descripcion) VALUES (?, ?, ?)`,
			r.id, r.nombre, r.descripcion,
		); err != nil {
			return fmt.Errorf("seed role %s: %w", r.nombre, err)
		}
		for _, p := range r.permisos {
			if _, err := s.db.Exec(
				`INSERT OR IGNORE INTO rol_permisos (rol_id, permiso) VALUES (?, ?)`, r.id, p,
			); err != nil {
				return fmt.Errorf("seed permission %s/%s: %w", r.nombre, p, err)
			}
		}
	}

	if _, err := s.db.Exec(`
		INSERT OR IGNORE INTO procesos
			(id, codigo, nombre, descripcion, clasificacion, objetivo, version, activo, creado_en)
		VALUES (?, ?, ?, ?, ?, ?, ?, 1, ?)`,
		"proc-lab", "PROC-LAB",
		"Laboratory exam request, execution and delivery",
		"Starts when the physician requests a lab exam and ends when the result is recorded, notified and validated.",
		"clinical",
		"Reduce cycle time and increase on-time delivery with full traceability.",
		1, now,
	); err != nil {
		return fmt.Errorf("seed process: %w", err)
	}

	etapas := []struct {
		id, nombre, descripcion, rol string
		orden, sla                   int
	}{
		{"etapa-solicitud", "Request creation", "The physician creates the exam request.", "role-medico", 1, 0},
		{"etapa-revision", "Review and approval", "Laboratory approves, observes or rejects the request.", "role-laboratorio", 2, 2},
		{"etapa-ejecucion", "Execution", "Sample processing and exam execution.", "role-laboratorio", 3, 12},
		{"etapa-registro", "Result recording", "The result is recorded and the request becomes result_recorded.", "role-laboratorio", 4, 4},
		{"etapa-entrega", "Notification and delivery", "The physician or patient is notified and the request is delivered.", "role-recepcion", 5, 6},
	}

	for _, e := range etapas {
		if _, err := s.db.Exec(`
			INSERT OR IGNORE INTO etapas
				(id, proceso_id, orden, nombre, descripcion, rol_responsable_id, sla_horas)
			VALUES (?, 'proc-lab', ?, ?, ?, ?, ?)`,
			e.id, e.orden, e.nombre, e.descripcion, e.rol, e.sla,
		); err != nil {
			return fmt.Errorf("seed stage %s: %w", e.nombre, err)
		}
	}

	examenes := []struct {
		id, codigo, nombre, area string
	}{
		{"exam-hemograma", "HEM-01", "Complete blood count", "Hematology"},
		{"exam-glucosa", "GLU-01", "Fasting glucose", "Biochemistry"},
		{"exam-perfil", "PER-01", "Lipid panel", "Biochemistry"},
		{"exam-orina", "ORI-01", "Urinalysis", "Clinical analysis"},
		{"exam-urocultivo", "CUL-01", "Urine culture", "Microbiology"},
	}

	for _, e := range examenes {
		if _, err := s.db.Exec(`
			INSERT OR IGNORE INTO tipos_examen (id, codigo, nombre, area, activo, creado_en)
			VALUES (?, ?, ?, ?, 1, ?)`,
			e.id, e.codigo, e.nombre, e.area, now,
		); err != nil {
			return fmt.Errorf("seed exam type %s: %w", e.codigo, err)
		}

		// Initial SLA policy: urgent 4h, routine 24h, effective since the
		// process definition. It is append-only: changing it means inserting a
		// newer row, never updating this one.
		for _, r := range []struct {
			id, prioridad string
			horas         int
		}{
			{e.id + "-urgent", "urgent", 4},
			{e.id + "-routine", "routine", 24},
		} {
			if _, err := s.db.Exec(`
				INSERT OR IGNORE INTO sla_reglas
					(id, tipo_examen_id, prioridad, horas, vigente_desde, creado_en)
				VALUES (?, ?, ?, ?, '2020-01-01T00:00:00Z', ?)`,
				r.id, e.id, r.prioridad, r.horas, now,
			); err != nil {
				return fmt.Errorf("seed sla rule %s: %w", r.id, err)
			}
		}
	}

	// Baseline and target values, transcribed from the process definition
	// document (sections 7 and 8). These are the only "before" numbers stored:
	// everything else is computed from system records.
	referencia := []struct {
		indicador, nombre, unidad, sentido, fuente string
		base, meta                                 float64
	}{
		{"ciclo_horas", "Average cycle time", "hours", "lower_is_better",
			"Definicion del Proceso y Mejora S7-S8", 48, 24},
		{"cumplimiento_pct", "On-time completion", "%", "higher_is_better",
			"Definicion del Proceso y Mejora S7-S8", 60, 90},
		{"duplicados_pct", "Lost or duplicated requests", "%", "lower_is_better",
			"Definicion del Proceso y Mejora S7-S8", 15, 2},
		{"notificacion_pct", "Results notified on time", "%", "higher_is_better",
			"Definicion del Proceso y Mejora S7-S8", 50, 95},
		{"urgentes_pct", "Urgent exams served on time", "%", "higher_is_better",
			"Definicion del Proceso y Mejora S7-S8", 40, 95},
		{"retrabajo_pct", "Rework from recording errors", "%", "lower_is_better",
			"Definicion del Proceso y Mejora S7-S8", 10, 2},
	}

	for _, r := range referencia {
		if _, err := s.db.Exec(`
			INSERT OR IGNORE INTO indicadores_referencia
				(indicador, nombre, unidad, base_valor, meta_valor, sentido, fuente)
			VALUES (?, ?, ?, ?, ?, ?, ?)`,
			r.indicador, r.nombre, r.unidad, r.base, r.meta, r.sentido, r.fuente,
		); err != nil {
			return fmt.Errorf("seed reference %s: %w", r.indicador, err)
		}
	}

	defaults := map[string]string{
		"notificacion_max_horas": "2",
		"zona_horaria":           "America/Bogota",
		// panel_alerta_horas is how far ahead of its frozen SLA an open request
		// enters the control panel's risk list.
		"panel_alerta_horas": "4",
	}
	for k, v := range defaults {
		if _, err := s.db.Exec(`
			INSERT OR IGNORE INTO config (clave, valor, actualizado_en) VALUES (?, ?, ?)`,
			k, v, now,
		); err != nil {
			return fmt.Errorf("seed config %s: %w", k, err)
		}
	}

	if err := s.bootstrapUsers(now); err != nil {
		return err
	}
	// Historical (AS-IS) records: a migrated snapshot of the manual process so
	// the "real" report has a baseline period to compare against the TO-BE
	// simulation. Idempotent and isolated from the simulated scenario.
	return s.seedHistoricalData()
}

// bootstrapUsers creates one demo user per role when the table is empty, so the
// system is usable on first boot.
func (s *Store) bootstrapUsers(now string) error {
	var count int
	if err := s.db.Get(&count, `SELECT COUNT(*) FROM usuarios`); err != nil {
		return fmt.Errorf("count users: %w", err)
	}
	if count > 0 {
		return nil
	}

	hash, err := HashPassword(DemoPassword)
	if err != nil {
		return err
	}

	users := []struct {
		id, nombre, email, rol string
	}{
		{"user-direccion", "Ana Torres", "direccion@clinica.test", "role-direccion"},
		{"user-medico", "Dr. Luis Ramos", "medico@clinica.test", "role-medico"},
		{"user-laboratorio", "Carla Mendez", "laboratorio@clinica.test", "role-laboratorio"},
		{"user-recepcion", "Jorge Pena", "recepcion@clinica.test", "role-recepcion"},
	}

	for _, u := range users {
		if _, err := s.db.Exec(`
			INSERT INTO usuarios (id, nombre, email, password_hash, rol_id, activo, creado_en)
			VALUES (?, ?, ?, ?, ?, 1, ?)`,
			u.id, u.nombre, u.email, hash, u.rol, now,
		); err != nil {
			return fmt.Errorf("bootstrap user %s: %w", u.email, err)
		}
	}
	return nil
}
