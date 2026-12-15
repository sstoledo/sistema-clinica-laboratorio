# Documento de Definición del Proceso y Mejora
## Proyecto: Sistema de Gestión de Procesos – Clínica San Pedro

---

## 1. Proceso organizacional seleccionado

**Nombre del proceso:** Solicitud, ejecución y entrega de exámenes de laboratorio.

**Descripción:**
Proceso que inicia cuando el médico solicita un examen de laboratorio durante o después de la consulta, y termina cuando el resultado está registrado, disponible y notificado al médico o al paciente.

**Justificación de la elección:**
- Ya está definido en el PDF de arquitectura empresarial (eventos "examen solicitado" y "resultado listo", roles médico y laboratorio, objeto "resultado de examen").
- Presenta dolor visible y medible: demoras, pérdida de solicitudes, falta de trazabilidad y ausencia de indicadores.
- Encaja de forma directa con los 8 módulos del sistema requerido.
- Alcance manejable: no depende de farmacia ni facturación.
- Permite demostrar mejora con línea base y metas claras.

**Alcance:**
- **Inicio:** el médico genera la solicitud de examen.
- **Fin:** el resultado está registrado, notificado y validado.
- **Roles involucrados:** Médico, Personal de laboratorio, Recepcionista (apoyo), Paciente (destinatario).
- **Objetos de información:** Solicitud de examen, Resultado de examen, Historia clínica.

---

## 2. Problemas identificados (situación actual – AS-IS)

| # | Problema | Dónde ocurre | Impacto |
|---|---|---|---|
| 1 | Solicitudes en papel o verbales que se pierden o se duplican | Entre médico y laboratorio | Exámenes repetidos, demoras, costos adicionales |
| 2 | No hay trazabilidad del estado del examen | Médico, laboratorio y paciente | Llamadas innecesarias, incertidumbre, retrabajo |
| 3 | Resultados que no se notifican a tiempo | Laboratorio hacia médico o paciente | Retraso en diagnóstico, paciente regresa sin resultado |
| 4 | Falta de priorización de exámenes urgentes | Laboratorio | Casos urgentes esperan lo mismo que los rutinarios |
| 5 | No se miden tiempos ni cumplimiento | Dirección y laboratorio | No se puede saber si el laboratorio cumple o no |
| 6 | Errores de registro manual de resultados | Laboratorio | Datos mal transcritos, resultados incorrectos, riesgo clínico |

---

## 3. Flujo actual del proceso (AS-IS)

1. Médico atiende consulta.
2. Médico anota la solicitud de examen en papel o la dicta.
3. Recepción o el médico lleva la solicitud a laboratorio.
4. Laboratorio recibe la solicitud (a veces no la recibe).
5. Laboratorio realiza el examen.
6. Laboratorio anota el resultado en papel o en un archivo.
7. El resultado se entrega en mano o se deja en un casillero.
8. El médico o el paciente lo busca.
9. Recepción o facturación cierra el ciclo.

**Pasos críticos con problemas:** 2, 3, 4, 6, 7 y 8 (manuales, sin trazabilidad y sin medición).

---

## 4. Flujo propuesto con el sistema (TO-BE)

1. Médico crea **solicitud de examen** en el sistema (Módulo 4: Gestión de solicitudes).
2. El sistema registra la solicitud con estado "pendiente", prioridad y fecha.
3. Laboratorio recibe la solicitud y la **aprueba, observa o rechaza** (Módulo 5: Gestión de aprobaciones).
4. El sistema crea una **actividad** asignada al personal de laboratorio con fecha (Módulo 3: Gestión de actividades).
5. Laboratorio registra el **resultado** del examen.
6. El sistema cambia el estado a "resultado listo" y notifica al médico o al paciente.
7. Médico o paciente consulta el resultado.
8. El sistema calcula **indicadores** de tiempo y cumplimiento (Módulo 6: Gestión de indicadores).
9. **Reportes** y **panel de control** muestran el desempeño del proceso (Módulos 7 y 8).

---

## 5. Solicitudes y aprobaciones del proceso

### 5.1 Solicitud de examen
- **Creada por:** Médico.
- **Datos:** paciente, tipo de examen, prioridad, fecha de solicitud, observaciones.
- **Estados:** pendiente → en revisión → aprobada / observada / rechazada → en proceso → resultado registrado → entregado.

### 5.2 Aprobación
- **Aprueba:** Personal de laboratorio.
- **Puede:** aprobar, observar o rechazar.
- **Motivos de observación:** falta de información, prioridad mal definida, examen no disponible.
- **Motivos de rechazo:** solicitud duplicada, examen no corresponde, datos incompletos.

### 5.3 Aprobación de resultado (opcional)
- **Aprueba:** Médico.
- **Función:** validar el resultado antes de entregarlo al paciente.

---

## 6. Indicadores y fórmulas

| Indicador | Fórmula | Qué mide |
|---|---|---|
| Tiempo de ciclo | Fecha de resultado – Fecha de solicitud | Eficiencia |
| Cumplimiento | Solicitudes con resultado a tiempo / Total de solicitudes | Confiabilidad |
| Tasa de observación | Solicitudes observadas / Total de solicitudes | Calidad de la solicitud |
| Tasa de rechazo | Solicitudes rechazadas / Total de solicitudes | Calidad del proceso |
| Productividad | Exámenes completados / Usuario / Periodo | Desempeño |
| Tasa de retrabajo | Exámenes repetidos / Total de exámenes | Eficiencia |
| Priorización | Urgentes atendidos a tiempo / Urgentes totales | Capacidad de respuesta |

---

## 7. Línea base (situación actual estimada)

| Indicador | Valor actual |
|---|---|
| Tiempo promedio de ciclo | 48 horas |
| Cumplimiento dentro de plazo | 60% |
| Solicitudes perdidas o duplicadas | 15% |
| Resultados notificados a tiempo | 50% |
| Exámenes urgentes atendidos a tiempo | 40% |
| Retrabajo por errores de registro | 10% |

> Nota: valores estimados a partir de una semana típica de operación. Se recomienda validarlos con el personal de la clínica.

---

## 8. Meta de mejora (situación propuesta – TO-BE)

| Indicador | Meta |
|---|---|
| Tiempo promedio de ciclo | ≤ 24 horas |
| Cumplimiento dentro de plazo | ≥ 90% |
| Solicitudes perdidas o duplicadas | ≤ 2% |
| Resultados notificados a tiempo | ≥ 95% |
| Exámenes urgentes atendidos a tiempo | ≥ 95% |
| Retrabajo por errores de registro | ≤ 2% |

---

## 9. Cómo se demuestra la mejora

1. **Carga de datos de prueba:** se ingresan solicitudes, aprobaciones, actividades y resultados en el sistema.
2. **Simulación del proceso:** se ejecuta el flujo TO-BE con casos realistas.
3. **Cálculo automático:** el sistema calcula los indicadores definidos.
4. **Visualización:** el panel de control y los reportes muestran los resultados.
5. **Comparación:** se presenta una tabla antes/después con línea base vs. resultados del sistema.
6. **Conclusión:** se evidencia la reducción de tiempos, el aumento de cumplimiento y la disminución de errores.

---

## 10. Relación con los módulos del sistema

| Módulo | Relación con el proceso |
|---|---|
| 1. Gestión de usuarios | Define roles: médico, laboratorio, recepción, dirección |
| 2. Gestión de procesos | Documenta el proceso de laboratorio y sus etapas |
| 3. Gestión de actividades | Asigna tareas al personal de laboratorio con fechas |
| 4. Gestión de solicitudes | Registra y da seguimiento a solicitudes de examen |
| 5. Gestión de aprobaciones | Permite aprobar, observar o rechazar solicitudes |
| 6. Gestión de indicadores | Calcula tiempos, cumplimiento y productividad |
| 7. Reportes | Genera reportes de desempeño del proceso |
| 8. Panel de control | Visualiza indicadores y estado de las solicitudes |

---

## 11. Resumen de lo que faltaba del PDF y cómo se completó

| Lo que faltaba | Cómo se completó |
|---|---|
| Problemas identificados | Se definieron 6 problemas concretos con impacto |
| Proceso seleccionado | Se eligió laboratorio por ser medible y alineado al PDF |
| Flujo AS-IS | Se describieron 9 pasos con sus fallas |
| Flujo TO-BE | Se describieron 9 pasos con los módulos del sistema |
| Solicitudes y aprobaciones | Se definieron estados y responsables |
| Indicadores | Se definieron 7 indicadores con fórmula |
| Línea base | Se estimaron valores actuales realistas |
| Meta de mejora | Se definieron valores objetivo alcanzables |
| Demostración de mejora | Se definió el método de comparación antes/después |

---

**Fin del documento.**