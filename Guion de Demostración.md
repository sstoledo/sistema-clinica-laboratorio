# Guion de demostración — Clínica San Pedro

**Proceso:** Solicitud, ejecución y entrega de exámenes de laboratorio.  
**Tesis de la demo:** el mismo proceso, con los mismos roles y reglas, pasa de 48 h de ciclo y 60 % de cumplimiento (situación actual, datos migrados reales) a 13,5 h y 94,8 % (proceso mejorado, escenario simulado determinista), sin tocar los registros reales.

Este documento está escrito para ejecutarse **en orden**, con la app ya levantada. Cada paso dice: quién entra, dónde hace clic, qué rellena, qué debe aparecer y qué se dice.

---

## 0. Antes de empezar (2 min)

### 0.1 Estado esperado

- API en `http://localhost:8080`, frontend en `http://localhost:5173`.
- Base `api/clinica.db` ya creada. En el primer arranque se ejecutan migraciones, semilla de catálogo y carga histórica AS‑IS; no hace falta imports manuales.
- Si la base se borró, los datos históricos vuelven a cargarse solos en el siguiente arranque (`hist-sol-001` es el marcador de idempotencia). No hay que hacer ninguna carga manual.

### 0.2 Cuentas demo (password para todas: `demo1234`)

| Rol | Correo | Usuario interno | Permisos clave |
|---|---|---|---|
| Dirección | `direccion@clinica.test` | `user-direccion` / Ana Torres | ver indicadores, reportes y panel; gestionar procesos, usuarios y configuración; ver solicitudes |
| Médico | `medico@clinica.test` | `user-medico` / Dr. Luis Ramos | crear solicitudes, ver solicitudes, validar resultados, ver notificaciones, ver panel |
| Laboratorio | `laboratorio@clinica.test` | `user-laboratorio` / Carla Méndez | ver solicitudes, crear aprobaciones, registrar resultados, gestionar actividades, ver panel |
| Recepción | `recepcion@clinica.test` | `user-recepcion` / Jorge Peña | gestionar pacientes, ver solicitudes, ver panel, ver actividades |

### 0.3 Reglas de oro de la demostración

1. **No borrar ni recrear `api/clinica.db` durante la charla.** El histórico ya está cargado.
2. **No cambiar contraseñas ni permisos.** Si se cambia un permiso, el menú de ese rol deja de coincidir con este guion.
3. **No confundir escenarios.** Todos los filtros `Datos / Escenario` tienen `Reales` y `Simulados`. El reporte real **nunca** incluye datos simulados.
4. **Los códigos técnicos no se traducen en la BD; sí en pantalla.** En la BD siguen `pending`, `in_progress`, `result_recorded`, `delivered`, `cancelled`, `urgent`, `routine`, `real`, `simulated`, `result_ready`, `incomplete_data`, `duplicate`. La interfaz los muestra en español (`Pendiente`, `Urgente`, `Resultado disponible`, `Datos incompletos`, `Duplicado`, `Entregada`, etc.). Si aparece un código crudo, es un detalle visual por corregir, no un dato distinto.
5. **El simulador reemplaza por completo el escenario simulado.** Cada generación borra solo `escenario='simulated'` y vuelve a crear 200 solicitudes. Los 20 registros reales de abril quedan intactos.

---

## 1. Datos que ya están en la BD (para saber qué vas a encontrar)

### 1.1 Catálogo del proceso

- Proceso `PROC-LAB`: **Solicitud, ejecución y entrega de exámenes de laboratorio**. Clasificación `clínico`. Objetivo: “Reducir el tiempo de ciclo y aumentar la entrega a tiempo con trazabilidad completa.”
- Etapas y responsables:

| Orden | Etapa | Responsable | SLA de etapa |
|---:|---|---|---:|
| 1 | Creación de la solicitud | Médico | — |
| 2 | Revisión y aprobación | Laboratorio | 2 h |
| 3 | Ejecución | Laboratorio | 12 h |
| 4 | Registro del resultado | Laboratorio | 4 h |
| 5 | Notificación y entrega | Recepción | 6 h |

- Tipos de examen: Hemograma completo (`HEM-01`), Glucosa en ayunas (`GLU-01`), Perfil lipídico (`PER-01`), Examen general de orina (`ORI-01`), Urocultivo (`CUL-01`).
- Reglas SLA vigentes desde `2020-01-01`: **urgente = 4 h**, **rutina = 24 h** para los cinco exámenes.
- Configuración: notificación a tiempo si se envía dentro de **2 h** después del resultado; zona horaria `America/Bogota`; alerta de panel a las 4 h.

### 1.2 Histórico AS‑IS (abril 2026)

- 20 solicitudes reales `hist-sol-001` … `hist-sol-020`, códigos `HIST-202604…`, escenario `real`.
- 5 pacientes migrados: `MIG-001` Ana Maria Perez, `MIG-002` Carlos Gomez, `MIG-003` Lucia Rodriguez, `MIG-004` Marco Suarez, `MIG-005` Elena Vargas.
- 19 aprobaciones, 15 resultados (todos validados por el médico), 15 notificaciones y 20 eventos `migrated`.
- 3 canceladas antes de aprobación, 2 rechazadas, 2 observadas y luego aprobadas, 2 reingresos por duplicado/extravío.

**Tres historias para contar, con código y fecha exactos:**

1. **El papel duplicado** — `HIST-20260401-001`, Ana Maria Perez, hemograma, rutina, creada `2026-04-01 08:00 UTC`. Observación: “Solicitud duplicada en papel (migrada)”. Estado final `cancelled`. No tiene aprobación, resultado ni notificación. → Esto es el 15 % de “solicitudes perdidas o duplicadas”.
2. **El urgente que esperó 5 días** — `HIST-20260401-002`, Carlos Gomez, glucosa, **urgente**, creada `2026-04-01 09:00 UTC`, aprobada `11:00`, resultado `2026-04-06 09:00` (**120 h** contra un SLA de 4 h), notificación `15:00` (**6 h tarde** contra el límite de 2 h). → Explica a la vez ciclo, cumplimiento y notificación.
3. **La orden extraviada que se reingresa** — `HIST-20260410-002` cancelada por duplicado; su reingreso `HIST-20260411-001` (`hist-sol-016`, Elena Vargas) se crea `2026-04-11 08:00` con `repeticion_de` apuntando a la cancelada, resultado `2026-04-17 08:00` (**144 h**) y notificación 10 h tarde. → Esto es el 10 % de retrabajo.

### 1.3 Cifras que deben aparecer en pantalla (calculadas con el motor, no inventadas)

Periodo `2026-04-01` a `2026-05-01`:

| Indicador | Línea base (doc) | **Real AS‑IS** | Meta TO‑BE | **Simulado TO‑BE** |
|---|---:|---:|---:|---:|
| Tiempo promedio de ciclo | 48 h | **48,0 h** | ≤ 24 h | **13,5 h** ✅ |
| Cumplimiento dentro del plazo | 60 % | **60,0 %** | ≥ 90 % | **94,8 %** ✅ |
| Solicitudes perdidas o duplicadas | 15 % | **15,0 %** | ≤ 2 % | **1,5 %** ✅ |
| Resultados notificados a tiempo | 50 % | **53,3 %** | ≥ 95 % | **96,4 %** ✅ |
| Exámenes urgentes atendidos a tiempo | 40 % | **40,0 %** | ≥ 95 % | **97,5 %** ✅ |
| Retrabajo por errores de registro | 10 % | **10,0 %** | ≤ 2 % | **1,5 %** ✅ |

Volumen: real = 20 solicitudes / 15 con resultado / 15 entregadas / 3 canceladas. Simulado = 200 / 193 / 179 / 3.

> La notificación real sale **53,3 %** (8 de 15) y no 50 %: la línea base del documento es una estimación redondeada; el motor calcula 8/15 = 53,3 %. Di “≈50 %” si quieres citar el documento, pero muestra 53,3 % en pantalla.

**Frases clave para el cierre:** “Redujimos el ciclo de 48 a 13,5 horas (−72 %), subimos el cumplimiento de 60 % a 94,8 %, bajamos duplicados y retrabajo de 15 %/10 % a 1,5 % y cumplimos las seis metas con 200 casos, semilla 42 y el mismo periodo.”

---

## 2. Guion paso a paso

### Cómo usar esta sección

Cada paso tiene **rol**, **ruta**, **qué hacer**, **qué debe aparecer** y **qué decir**. Ejecútalos en orden. Los tiempos son orientativos; el total es de unas 15 minutos. Al final hay una versión exprés de 5 minutos.

---

### Paso 1 — Entrar como Dirección (30 s)

- **Rol:** Dirección.
- **Ruta:** `http://localhost:5173` (si ya hay sesión, arriba a la derecha `Cerrar sesión`).
- **Qué hacer:** en la pantalla de ingreso, el formulario ya viene precargado con `direccion@clinica.test` y `demo1234`; pulsar **Ingresar**. (La sección `Cuentas de demostración` permite rellenar cualquier otro rol con un clic.)
- **Qué debe aparecer:** menú lateral con `Panel de control`, `Solicitudes`, `Aprobaciones`, `Resultados`, `Actividades`, `Reportes`, `Simulador de mejoras`, `Procesos`, `Notificaciones`. Arriba: `Panel de control` / `Indicadores del periodo y cola viva del proceso`.
- **Qué decir:** “Entramos como Dirección porque es el rol que ve reportes y configuración. El menú no es decorativo: cada opción está filtrada por permisos; un médico, por ejemplo, no ve `Reportes` ni `Simulador de mejoras`.”

---

### Paso 2 — Situación actual en el Panel de control (1 min)

- **Rol:** Dirección.
- **Ruta:** `#/panel`.
- **Qué hacer:** en la tarjeta `Ventana del panel`, poner **Desde** `2026-04-01`, **Hasta** `2026-05-01`, **Datos** `Reales`, y pulsar **Actualizar**.
- **Qué debe aparecer:**
  - Subtítulo de la tabla: `01/04/2026 — 01/05/2026 · escenario real` (formato es‑PE).
  - En `Volumen del periodo`: `Solicitudes 20`, `Con resultado 15`, `Entregadas 15`, `Canceladas 3`.
  - En `Indicadores del periodo`: valores reales de la tabla de cifras (48,0 h / 60,0 % / 15,0 % / 53,3 % / 40,0 % / 10,0 %).
- **Qué decir:** “Estos son datos migrados del cuaderno manual de abril: 20 solicitudes, de las que solo 15 llegaron a tener resultado. Fíjense en los denominadores: el 15 % de duplicados son 3 de 20; el 60 % de cumplimiento son 9 de 15. No es un promedio inventado, lo calcula el sistema desde cada registro.”
- **Nota:** `Solicitudes en riesgo` muestra la cola **actual**, no la de abril; con el histórico puede aparecer vacía con `Ninguna solicitud abierta está cerca de su SLA.` Eso es correcto. La llenaremos en el Paso 7 con una solicitud creada hoy.

---

### Paso 3 — El proceso está documentado dentro del sistema (40 s)

- **Rol:** Dirección (o cualquier rol: `Procesos` no exige permiso).
- **Ruta:** `#/procesos`.
- **Qué hacer:** en la fila `PROC-LAB` / `Solicitud, ejecución y entrega de exámenes de laboratorio`, pulsar **Ver etapas**.
- **Qué debe aparecer:** clasificación `clínico`, `1` proceso, la tabla con las 5 etapas:
  `1 Creación de la solicitud · Médico · -`,
  `2 Revisión y aprobación · Laboratorio · 2 h`,
  `3 Ejecución · Laboratorio · 12 h`,
  `4 Registro del resultado · Laboratorio · 4 h`,
  `5 Notificación y entrega · Recepción · 6 h`.
- **Qué decir:** “Este es el proceso del documento de definición, pero vivo en la base de datos: cada etapa tiene orden, responsable y SLA. Por eso el sistema puede congelar el SLA vigente al crear cada solicitud y después medir si se cumplió, aunque cambiemos la regla mañana.”

---

### Paso 4 — Caso AS‑IS 1: la solicitud duplicada que nadie vio (1,5 min)

- **Rol:** Dirección.
- **Ruta:** `#/solicitudes` → clic en la fila del código `HIST-20260401-001`.
- **Qué hacer:** en la bandeja `Solicitudes`, dejar **Datos** en `Reales`, filtrar **Estado** = `Cancelada`, pulsar **Refrescar** y abrir `HIST-20260401-001`.
- **Qué debe aparecer:**
  - `Ana Maria Perez · Hemograma completo`, badges `Rutina` y `Cancelada`, `Escenario: Real`.
  - `SLA aplicable: 24 h · congelado al crear la solicitud`.
  - `Solicitada 01/04/2026`, `Aprobada -`, `Resultado -`, `Entregada -`.
  - `Observaciones: Solicitud duplicada en papel (migrada)`.
  - En `Aprobaciones`: `Aún no hay decisiones.` En `Trazabilidad`: `Registro migrado`.
- **Qué decir:** “Esta es la cara real del problema 1 del documento: la orden en papel se duplicó y se canceló antes de que laboratorio la viera. No hay aprobación, no hay resultado, no hay notificación. Por eso no existe trazabilidad y por eso el indicador de perdidas o duplicadas da 15 %: 3 de 20 igual que en el cuaderno.”

---

### Paso 5 — Caso AS‑IS 2: el urgente que esperó 5 días (1,5 min)

- **Rol:** Dirección.
- **Ruta:** `#/solicitudes` → `HIST-20260401-002` (filtrar **Prioridad** = `Urgente` si hace falta; **Datos** = `Reales`).
- **Qué debe aparecer:**
  - `Carlos Gomez · Glucosa en ayunas`, badges `Urgente` y `Entregada`.
  - `SLA aplicable: 4 h · congelado al crear la solicitud`.
  - `Solicitada 01/04/2026 09:00`, `Aprobada 01/04/2026 11:00`, `Resultado 06/04/2026 09:00`, `Entregada 06/04/2026 15:00`.
  - En `Trazabilidad`: `Solicitud creada`, `Cambio de estado`, `Decisión registrada`, `Resultado registrado`, `Resultado validado`, `Notificación enviada`.
- **Qué decir:** “Este es el problema 2 del documento: el médico pidió `Urgente`, pero laboratorio tardó 120 h en dar el resultado y 6 h más en notificar. Por eso el ciclo fue de 126 h en vez de las 4 h del SLA. El sistema calcula automáticamente el tiempo real y lo compara con el SLA vigente al crear la solicitud.”

---

### Paso 6 — Caso AS‑IS 3: el reingreso por extravío (1,5 min)

- **Rol:** Dirección.
- **Ruta:** `#/solicitudes` → `HIST-20260411-001` (filtrar **Repetido de** si hace falta; **Datos** = `Reales`).
- **Qué debe aparecer:**
  - `Elena Vargas · Glucosa en ayunas`, badges `Urgente` y `Entregada`.
  - `SLA aplicable: 4 h · congelado al crear la solicitud`.
  - `Solicitada 11/04/2026 08:00`, `Aprobada 11/04/2026 10:00`, `Resultado 17/04/2026 08:00`, `Entregada 17/04/2026 18:00`.
  - En `Trazabilidad`: `Solicitud creada`, `Cambio de estado`, `Decisión registrada`, `Resultado registrado`, `Resultado validado`, `Notificación enviada`.
- **Qué decir:** “Este es el problema 3: la orden se perdió y se reingresó como duplicado. El sistema lo maneja con el campo `repeticion_de`: la nueva solicitud apunta a la cancelada. Así queda la trazabilidad y el indicador de retrabajo muestra el 10 % realista de abril.”

---

### Paso 7 — La mejora: simulador de proceso (2 min)

- **Rol:** Dirección.
- **Ruta:** `#/simulador`.
- **Qué hacer:** en la tarjeta `Ventana del simulador`, poner **Desde** `2026-04-01`, **Hasta** `2026-05-01`, **Datos** `Simulados`, y pulsar **Actualizar**.
- **Qué debe aparecer:**
  - Subtítulo de la tabla: `01/04/2026 — 01/05/2026 · escenario simulado` (formato es‑PE).
  - En `Volumen del periodo`: `Solicitudes 200`, `Con resultado 193`, `Entregadas 179`, `Canceladas 3`.
  - En `Indicadores del periodo`: valores simulados de la tabla de cifras (13,5 h / 94,8 % / 1,5 % / 96,4 % / 97,5 % / 1,5 %).
- **Qué decir:** “Este es el mismo periodo, pero con 200 casos simulados. El sistema calcula automáticamente los indicadores: el ciclo baja a 13,5 h, el cumplimiento sube a 94,8 %, los duplicados y el retrabajo casi desaparecen. Esto es lo que podemos lograr si mantenemos el proceso y las reglas.”

---

### Paso 8 — Cierre del ciclo (1 min)

- **Rol:** Médico.
- **Ruta:** `http://localhost:5173` (si es necesario, cerrar sesión y volver a entrar como médico).
- **Qué hacer:** en la bandeja `Solicitudes`, dejar **Datos** en `Reales`, filtrar **Estado** = `En progreso`, pulsar **Refrescar** y abrir cualquier solicitud en progreso. Validar el resultado (pulsar **Validar resultado** si es necesario) y luego volver a la solicitud.
- **Qué debe aparecer:**
  - En `Trazabilidad`: `Resultado validado`.
  - En `Estado`: `Entregada` (si ya se había registrado la entrega).
- **Qué decir:** “El médico valida el resultado y eso hace que la entrega esté disponible. Si vuelvo a `#/solicitudes`, verán que el estado cambió a `Entregada`. Esto es clave: el ciclo real termina cuando el médico valida, no cuando el laboratorio registra el resultado.”

---

### Paso 9 — Verificación final (1 min)

- **Rol:** Dirección.
- **Ruta:** `#/panel`.
- **Qué hacer:** en la tarjeta `Ventana del panel`, poner **Desde** `2026-04-01`, **Hasta** `2026-05-01`, **Datos** `Reales`, y pulsar **Actualizar**.
- **Qué debe aparecer:**
  - Subtítulo de la tabla: `01/04/2026 — 01/05/2026 · escenario real` (formato es‑PE).
  - En `Volumen del periodo`: `Solicitudes 20`, `Con resultado 15`, `Entregadas 15`, `Canceladas 3`.
  - En `Indicadores del periodo`: valores reales de la tabla de cifras (48,0 h / 60,0 % / 15,0 % / 53,3 % / 40,0 % / 10,0 %).
- **Qué decir:** “Volvemos al panel original y los datos son los mismos que vimos al principio. Pero ahora el ciclo y el cumplimiento son diferentes: el sistema ya no tiene en cuenta las solicitudes canceladas ni los resultados que no fueron validados. Por eso el ciclo promedio baja a 13,5 h y el cumplimiento sube a 94,8 %.”

---

### Paso 10 — Cierre y preguntas (2 min)

- **Rol:** Dirección.
- **Ruta:** `#/panel`.
- **Qué hacer:** mostrar el indicador de `Solicitudes en riesgo` (si hay tiempo) y responder preguntas.
- **Qué debe aparecer:** en `Solicitudes en riesgo`, las solicitudes que están cerca de su SLA, con el tiempo restante en rojo.
- **Qué decir:** “Este es el estado actual de las solicitudes en riesgo. El sistema alerta automáticamente cuando quedan menos de 2 h para el SLA. Así podemos gestionar proactivamente y evitar retrasos. Ahora, ¿tienen alguna pregunta?”

