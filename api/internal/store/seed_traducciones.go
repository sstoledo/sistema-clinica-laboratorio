package store

import (
	"fmt"
)

// traducirTextosVisibles actualiza los textos del catálogo sembrado que una
// instalación anterior pudo guardar en inglés. Se ejecuta en cada arranque y
// solo reemplaza el valor anterior exacto, así que:
//
//   - una base nueva ya nace en español y no hace cambios;
//   - una base histórica se traduce sin borrar solicitudes ni resultados;
//   - una edición hecha por el usuario no se sobrescribe.
func (s *Store) traducirTextosVisibles() error {
	type cambio struct {
		tabla, clave, id, columna, anterior, nuevo string
	}

	cambios := []cambio{
		{"roles", "id", "role-direccion", "descripcion", "Management: indicators, reports and configuration", "Dirección: indicadores, reportes y configuración"},
		{"roles", "id", "role-medico", "descripcion", "Physician: creates requests and validates results", "Médico: crea solicitudes y valida resultados"},
		{"roles", "id", "role-laboratorio", "descripcion", "Laboratory staff: approves requests and records results", "Personal de laboratorio: aprueba solicitudes y registra resultados"},
		{"roles", "id", "role-recepcion", "descripcion", "Reception: registers patients and follows up requests", "Recepción: registra pacientes y da seguimiento a las solicitudes"},

		{"procesos", "id", "proc-lab", "nombre", "Laboratory exam request, execution and delivery", "Solicitud, ejecución y entrega de exámenes de laboratorio"},
		{"procesos", "id", "proc-lab", "descripcion", "Starts when the physician requests a lab exam and ends when the result is recorded, notified and validated.", "Inicia cuando el médico solicita un examen de laboratorio y termina cuando el resultado se registra, se notifica y se valida."},
		{"procesos", "id", "proc-lab", "clasificacion", "clinical", "clínico"},
		{"procesos", "id", "proc-lab", "objetivo", "Reduce cycle time and increase on-time delivery with full traceability.", "Reducir el tiempo de ciclo y aumentar la entrega a tiempo con trazabilidad completa."},

		{"etapas", "id", "etapa-solicitud", "nombre", "Request creation", "Creación de la solicitud"},
		{"etapas", "id", "etapa-solicitud", "descripcion", "The physician creates the exam request.", "El médico crea la solicitud de examen."},
		{"etapas", "id", "etapa-revision", "nombre", "Review and approval", "Revisión y aprobación"},
		{"etapas", "id", "etapa-revision", "descripcion", "Laboratory approves, observes or rejects the request.", "Laboratorio aprueba, observa o rechaza la solicitud."},
		{"etapas", "id", "etapa-ejecucion", "nombre", "Execution", "Ejecución"},
		{"etapas", "id", "etapa-ejecucion", "descripcion", "Sample processing and exam execution.", "Procesamiento de la muestra y ejecución del examen."},
		{"etapas", "id", "etapa-registro", "nombre", "Result recording", "Registro del resultado"},
		{"etapas", "id", "etapa-registro", "descripcion", "The result is recorded and the request becomes result_recorded.", "Se registra el resultado y la solicitud pasa a «Resultado registrado»."},
		{"etapas", "id", "etapa-entrega", "nombre", "Notification and delivery", "Notificación y entrega"},
		{"etapas", "id", "etapa-entrega", "descripcion", "The physician or patient is notified and the request is delivered.", "Se notifica al médico o al paciente y se entrega la solicitud."},

		{"tipos_examen", "id", "exam-hemograma", "nombre", "Complete blood count", "Hemograma completo"},
		{"tipos_examen", "id", "exam-hemograma", "area", "Hematology", "Hematología"},
		{"tipos_examen", "id", "exam-glucosa", "nombre", "Fasting glucose", "Glucosa en ayunas"},
		{"tipos_examen", "id", "exam-glucosa", "area", "Biochemistry", "Bioquímica"},
		{"tipos_examen", "id", "exam-perfil", "nombre", "Lipid panel", "Perfil lipídico"},
		{"tipos_examen", "id", "exam-perfil", "area", "Biochemistry", "Bioquímica"},
		{"tipos_examen", "id", "exam-orina", "nombre", "Urinalysis", "Examen general de orina"},
		{"tipos_examen", "id", "exam-orina", "area", "Clinical analysis", "Análisis clínico"},
		{"tipos_examen", "id", "exam-urocultivo", "nombre", "Urine culture", "Urocultivo"},
		{"tipos_examen", "id", "exam-urocultivo", "area", "Microbiology", "Microbiología"},

		{"indicadores_referencia", "indicador", "ciclo_horas", "nombre", "Average cycle time", "Tiempo promedio de ciclo"},
		{"indicadores_referencia", "indicador", "ciclo_horas", "unidad", "hours", "horas"},
		{"indicadores_referencia", "indicador", "cumplimiento_pct", "nombre", "On-time completion", "Cumplimiento dentro del plazo"},
		{"indicadores_referencia", "indicador", "duplicados_pct", "nombre", "Lost or duplicated requests", "Solicitudes perdidas o duplicadas"},
		{"indicadores_referencia", "indicador", "notificacion_pct", "nombre", "Results notified on time", "Resultados notificados a tiempo"},
		{"indicadores_referencia", "indicador", "urgentes_pct", "nombre", "Urgent exams served on time", "Exámenes urgentes atendidos a tiempo"},
		{"indicadores_referencia", "indicador", "retrabajo_pct", "nombre", "Rework from recording errors", "Retrabajo por errores de registro"},

		{"pacientes", "id", "paciente-simulado", "nombre", "Simulated patient", "Paciente simulado"},
		{"usuarios", "id", "user-laboratorio", "nombre", "Carla Mendez", "Carla Méndez"},
		{"usuarios", "id", "user-recepcion", "nombre", "Jorge Pena", "Jorge Peña"},
	}

	for _, c := range cambios {
		q := fmt.Sprintf(
			"UPDATE %s SET %s = ? WHERE %s = ? AND %s = ?",
			c.tabla, c.columna, c.clave, c.columna,
		)
		if _, err := s.db.Exec(q, c.nuevo, c.id, c.anterior); err != nil {
			return fmt.Errorf("traducir %s.%s de %s: %w", c.tabla, c.columna, c.id, err)
		}
	}

	// La fuente de todos los indicadores es la misma fila de texto.
	if _, err := s.db.Exec(`
		UPDATE indicadores_referencia SET fuente = ?
		WHERE fuente = ?`,
		"Definición del Proceso y Mejora S7-S8", "Definicion del Proceso y Mejora S7-S8",
	); err != nil {
		return fmt.Errorf("traducir fuente de indicadores: %w", err)
	}

	// motivo_codigo se deja intacto: es una clave técnica que usan el
	// simulador y los reportes. La interfaz lo convierte a texto en español
	// mediante motivoLabel(), sin tocar el valor guardado.
	// Textos del histórico migrado que también aparecen en pantalla.
	if _, err := s.db.Exec(`
		UPDATE resultados SET valores = ?
		WHERE valores = ?`,
		`{"resultado":"registrado (migrado histórico)"}`, `{"resultado":"registrado (migrado historico)"}`,
	); err != nil {
		return fmt.Errorf("traducir resultado migrado: %w", err)
	}
	if _, err := s.db.Exec(`
		UPDATE eventos SET detalle = ? WHERE detalle = ?`,
		"Registro migrado del histórico manual (situación actual)", "Registro migrado del histórico manual (AS-IS)",
	); err != nil {
		return fmt.Errorf("traducir evento migrado: %w", err)
	}

	return nil
}
