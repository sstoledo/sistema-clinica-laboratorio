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
		{"role-direccion", "direccion", "Dirección: indicadores, reportes y configuración",
			[]string{"indicadores:ver", "reportes:ver", "panel:ver", "usuarios:gestionar",
				"procesos:gestionar", "config:gestionar", "solicitudes:ver"}},
		{"role-medico", "medico", "Médico: crea solicitudes y valida resultados",
			[]string{"solicitudes:crear", "solicitudes:ver", "resultados:validar",
				"notificaciones:ver", "panel:ver", "actividades:ver"}},
		{"role-laboratorio", "laboratorio", "Personal de laboratorio: aprueba solicitudes y registra resultados",
			[]string{"solicitudes:ver", "aprobaciones:crear", "resultados:registrar",
				"actividades:gestionar", "actividades:ver", "panel:ver"}},
		{"role-recepcion", "recepcion", "Recepción: registra pacientes y da seguimiento a las solicitudes",
			[]string{"pacientes:gestionar", "solicitudes:ver", "panel:ver", "actividades:ver"}},
	}

	for _, r := range roles {
		if _, err := s.db.Exec(
			`INSERT OR IGNORE INTO roles (id, nombre, descripcion) VALUES (?, ?, ?)`,
			r.id, r.nombre, r.descripcion,
		); err != nil {
			return fmt.Errorf("sembrar rol %s: %w", r.nombre, err)
		}
		for _, p := range r.permisos {
			if _, err := s.db.Exec(
				`INSERT OR IGNORE INTO rol_permisos (rol_id, permiso) VALUES (?, ?)`, r.id, p,
			); err != nil {
				return fmt.Errorf("sembrar permiso %s/%s: %w", r.nombre, p, err)
			}
		}
	}

	if _, err := s.db.Exec(`
		INSERT OR IGNORE INTO procesos
			(id, codigo, nombre, descripcion, clasificacion, objetivo, version, activo, creado_en)
		VALUES (?, ?, ?, ?, ?, ?, ?, 1, ?)`,
		"proc-lab", "PROC-LAB",
		"Solicitud, ejecución y entrega de exámenes de laboratorio",
		"Inicia cuando el médico solicita un examen de laboratorio y termina cuando el resultado se registra, se notifica y se valida.",
		"clínico",
		"Reducir el tiempo de ciclo y aumentar la entrega a tiempo con trazabilidad completa.",
		1, now,
	); err != nil {
		return fmt.Errorf("sembrar proceso: %w", err)
	}

	etapas := []struct {
		id, nombre, descripcion, rol string
		orden, sla                   int
	}{
		{"etapa-solicitud", "Creación de la solicitud", "El médico crea la solicitud de examen.", "role-medico", 1, 0},
		{"etapa-revision", "Revisión y aprobación", "Laboratorio aprueba, observa o rechaza la solicitud.", "role-laboratorio", 2, 2},
		{"etapa-ejecucion", "Ejecución", "Procesamiento de la muestra y ejecución del examen.", "role-laboratorio", 3, 12},
		{"etapa-registro", "Registro del resultado", "Se registra el resultado y la solicitud pasa a «Resultado registrado».", "role-laboratorio", 4, 4},
		{"etapa-entrega", "Notificación y entrega", "Se notifica al médico o al paciente y se entrega la solicitud.", "role-recepcion", 5, 6},
	}

	for _, e := range etapas {
		if _, err := s.db.Exec(`
			INSERT OR IGNORE INTO etapas
				(id, proceso_id, orden, nombre, descripcion, rol_responsable_id, sla_horas)
			VALUES (?, 'proc-lab', ?, ?, ?, ?, ?)`,
			e.id, e.orden, e.nombre, e.descripcion, e.rol, e.sla,
		); err != nil {
			return fmt.Errorf("sembrar etapa %s: %w", e.nombre, err)
		}
	}

	examenes := []struct {
		id, codigo, nombre, area string
	}{
		{"exam-hemograma", "HEM-01", "Hemograma completo", "Hematología"},
		{"exam-glucosa", "GLU-01", "Glucosa en ayunas", "Bioquímica"},
		{"exam-perfil", "PER-01", "Perfil lipídico", "Bioquímica"},
		{"exam-orina", "ORI-01", "Examen general de orina", "Análisis clínico"},
		{"exam-urocultivo", "CUL-01", "Urocultivo", "Microbiología"},
	}

	for _, e := range examenes {
		if _, err := s.db.Exec(`
			INSERT OR IGNORE INTO tipos_examen (id, codigo, nombre, area, activo, creado_en)
			VALUES (?, ?, ?, ?, 1, ?)`,
			e.id, e.codigo, e.nombre, e.area, now,
		); err != nil {
			return fmt.Errorf("sembrar tipo de examen %s: %w", e.codigo, err)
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
				return fmt.Errorf("sembrar regla de SLA %s: %w", r.id, err)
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
		{"ciclo_horas", "Tiempo promedio de ciclo", "horas", "lower_is_better",
			"Definición del Proceso y Mejora S7-S8", 48, 24},
		{"cumplimiento_pct", "Cumplimiento dentro del plazo", "%", "higher_is_better",
			"Definición del Proceso y Mejora S7-S8", 60, 90},
		{"duplicados_pct", "Solicitudes perdidas o duplicadas", "%", "lower_is_better",
			"Definición del Proceso y Mejora S7-S8", 15, 2},
		{"notificacion_pct", "Resultados notificados a tiempo", "%", "higher_is_better",
			"Definición del Proceso y Mejora S7-S8", 50, 95},
		{"urgentes_pct", "Exámenes urgentes atendidos a tiempo", "%", "higher_is_better",
			"Definición del Proceso y Mejora S7-S8", 40, 95},
		{"retrabajo_pct", "Retrabajo por errores de registro", "%", "lower_is_better",
			"Definición del Proceso y Mejora S7-S8", 10, 2},
	}

	for _, r := range referencia {
		if _, err := s.db.Exec(`
			INSERT OR IGNORE INTO indicadores_referencia
				(indicador, nombre, unidad, base_valor, meta_valor, sentido, fuente)
			VALUES (?, ?, ?, ?, ?, ?, ?)`,
			r.indicador, r.nombre, r.unidad, r.base, r.meta, r.sentido, r.fuente,
		); err != nil {
			return fmt.Errorf("sembrar referencia %s: %w", r.indicador, err)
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
			return fmt.Errorf("sembrar configuración %s: %w", k, err)
		}
	}

	if err := s.bootstrapUsers(now); err != nil {
		return err
	}
	// Historical (AS-IS) records: a migrated snapshot of the manual process so
	// the "real" report has a baseline period to compare against the TO-BE
	// simulation. Idempotent and isolated from the simulated scenario.
	if err := s.seedHistoricalData(); err != nil {
		return err
	}
	// Databases created by an earlier build keep their rows; normalise the
	// visible catalogue text to Spanish without deleting or replacing them.
	return s.traducirTextosVisibles()
}

// bootstrapUsers creates one demo user per role when the table is empty, so the
// system is usable on first boot.
func (s *Store) bootstrapUsers(now string) error {
	var count int
	if err := s.db.Get(&count, `SELECT COUNT(*) FROM usuarios`); err != nil {
		return fmt.Errorf("contar usuarios: %w", err)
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
		{"user-laboratorio", "Carla Méndez", "laboratorio@clinica.test", "role-laboratorio"},
		{"user-recepcion", "Jorge Peña", "recepcion@clinica.test", "role-recepcion"},
	}

	for _, u := range users {
		if _, err := s.db.Exec(`
			INSERT INTO usuarios (id, nombre, email, password_hash, rol_id, activo, creado_en)
			VALUES (?, ?, ?, ?, ?, 1, ?)`,
			u.id, u.nombre, u.email, hash, u.rol, now,
		); err != nil {
			return fmt.Errorf("crear usuario inicial %s: %w", u.email, err)
		}
	}
	return nil
}
