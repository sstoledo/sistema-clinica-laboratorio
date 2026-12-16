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
  - En `Trazabilidad`: `Solicitud creada`, `Cambio de estado`, `Decisión registrada`, `Resultado registrado`, `Resultado validado`, `Registro migrado`.
  - En `Resultado`: badge `Validado` y `Validado por Dr. Luis Ramos`.
- **Qué decir:** “Solicitud urgente con SLA de 4 horas: el resultado se registró 120 horas después. Encima se notificó 6 horas más tarde, cuando el límite configurado es 2 horas. Un solo registro explica tres indicadores: ciclo, cumplimiento y notificación. El médico no tenía forma de saber dónde estaba ese examen.”
- **Extra opcional (30 s):** abrir `HIST-20260411-001` y mostrar `Repetición de hist-sol-010`: es el reingreso de una orden duplicada extraviada; se tardó 144 h. “Ahí está el 10 % de retrabajo.”

---

### Paso 6 — Reporte AS‑IS: la línea base medida (2 min) ★ momento clave

- **Rol:** Dirección.
- **Ruta:** `#/reportes`.
- **Qué hacer:** **Desde** `2026-04-01`, **Hasta** `2026-05-01`, **Datos** `Reales`, pulsar **Generar reporte**.
- **Qué debe aparecer:**
  - Arriba: `Indicadores con datos 6/6`, `Cumplen la meta 0`, `Solicitudes del periodo 20`.
  - Subtítulo de la tabla: `01/04/2026 — 01/05/2026 · escenario real`.
  - Tabla `Línea base, meta y valor calculado` con columnas `Indicador`, `Línea base`, `Meta`, `Calculado`, `Muestra`, `Escala`, `Resultado`. Las seis celdas de `Resultado` dicen `No cumple` (con `Peor que la base` cuando aplica).
  - `Decisiones del periodo`: `19` registradas, `15` aprobadas, `2` observadas, `2` rechazadas, `Tasa de observación 10,5 %`, `Tasa de rechazo 10,5 %`, `Tiempo promedio de aprobación 1,9 h`.
  - `Estado de las solicitudes`: `Entregada 15`, `Cancelada 3`, `Rechazada 2`.
  - `Productividad por usuario`: `Carla Méndez · laboratorio · 15 resultados registrados · 0 actividades completadas`.
- **Qué decir:** “Esta es la línea base real, calculada por el mismo motor que usaremos para la simulación: ciclo 48,0 h, cumplimiento 60,0 %, duplicados 15,0 %, notificación 53,3 %, urgentes 40,0 %, retrabajo 10,0 %. Ninguna de las seis metas se cumple. El 53,3 % es 8 de 15 notificaciones a tiempo; el documento redondea esa línea base a 50 %.”

---

### Paso 7 — El flujo digital en vivo: de la solicitud a la notificación (3 min)

> Este paso crea **una solicitud real con fecha de hoy**. Por eso no cambia el reporte de abril del Paso 6: se guarda para mostrar el flujo, no para mezclar periodos.

**7a. Médico crea la solicitud**

- **Rol:** médico. Cerrar sesión e ingresar con `medico@clinica.test` / `demo1234`.
- **Ruta:** `#/solicitudes`, **Datos** `Reales`, botón **Nueva solicitud**.
- **Rellenar:** `Paciente` = `Ana Maria Perez · MIG-001`; `Tipo de examen` = `Hemograma completo (HEM-01)`; `Prioridad` = `Urgente`; `Observaciones` = `Demo: control urgente`.
- **Acción:** **Registrar solicitud**. Aparece el toast `Solicitud <código> registrada`. **Anota ese código**; lo usamos abajo como `<NUEVO>`.
- **Qué decir:** “El médico ya no escribe en papel: elige paciente, examen y prioridad. El sistema congela el SLA de 4 horas en ese momento.”
- **Opcional:** si no existe el paciente, el rol Recepción puede crearlo aquí mismo con **Nuevo paciente** (`Documento`, `Nombre completo`, `Teléfono`, **Registrar paciente**).

**7b. Laboratorio aprueba y ejecuta**

- **Rol:** laboratorio. Cerrar sesión e ingresar con `laboratorio@clinica.test` / `demo1234`.
- **Ruta:** `#/solicitudes/<NUEVO>` (o desde `#/aprobaciones`, donde la cola dice `Cola de revisión` y el botón directo **Aprobar**).
- **Acciones en el detalle, en este orden:**
  1. Estado `Pendiente` → botón **Iniciar revisión** → `En revisión`. Toast: `Solicitud en revisión`.
  2. Bloque `Decisión de aprobación`: **Decisión** = `Aprobar` (opciones `Aprobar` / `Observar` / `Rechazar`), **Motivo (código)** y **Comentario** se dejan vacíos → **Registrar decisión**. Toast: `Decisión registrada`. Estado `Aprobada`.
  3. Botón **Iniciar ejecución del examen** → `En ejecución`.
  4. Bloque `Registrar resultado`: **Valores (JSON)** = `{"hemoglobina": 14.2, "hematocrito": 42.1}` (copiar tal cual), **Observación** = `Demo de flujo` → **Guardar resultado**. Toast: `Resultado registrado y médico notificado`. Estado `Resultado registrado`.
- **Qué decir:** “Cada movimiento dispara una decisión o un resultado y queda en `Trazabilidad`: `Solicitud creada`, `Cambio de estado`, `Decisión registrada`, `Resultado registrado`. Observar o rechazar exige motivo: ese motivo es el que alimenta el indicador de retrabajo.”
- **Importante:** si se prueba `Observar` o `Rechazar`, escribir un código como `muestra_insuficiente` o `duplicate`; la interfaz lo mostrará como `Muestra insuficiente` o `Duplicado`.

**7c. Médico valida y recibe el aviso**

- **Rol:** médico. Cerrar sesión e ingresar con `medico@clinica.test` / `demo1234`.
- **Ruta:** `#/resultados`, tarjeta `Por validar`, botón **Validar** en la fila `<NUEVO>`. Toast: `Resultado de <NUEVO> validado`.
- **Ruta:** `#/notificaciones`. Debe aparecer una fila con `Solicitud <NUEVO>`, `Tipo = Resultado disponible`, `Estado = Nueva`, y botón **Marcar leída**. Pulsarlo → toast `Notificación marcada como leída`.
- **Qué decir:** “La validación médica no sobrescribe una firma anterior: se conserva la primera. Y la notificación llega a la bandeja del médico por sesión; nadie puede leer la bandeja de otro usuario.”
- **Cierre del ciclo:** volver a laboratorio y en `#/solicitudes/<NUEVO>` pulsar **Registrar entrega al paciente** → `Entregada`. (Hacerlo **después** de validar: el botón **Validar resultado** solo aparece mientras el estado es `Resultado registrado`.)

---

### Paso 8 — Generar el escenario mejorado (1,5 min)

- **Rol:** Dirección. Cerrar sesión e ingresar con `direccion@clinica.test` / `demo1234`.
- **Ruta:** `#/simulador`. Encabezado: `Generar escenario del proceso mejorado`.
- **Qué hacer — no dejar los valores por defecto:**

| Campo | Valor a escribir | Por qué |
|---|---|---|
| `Semilla` | `42` | Igualdad entre ejecuciones: misma semilla, mismos números. |
| `Solicitudes` | `200` | Muestra suficiente para que los porcentajes sean creíbles. |
| `Días del escenario` | `30` | Cubre todo abril. |
| `Desde` | `2026-04-01` | **Clave:** el valor por defecto es el primer día del mes actual. Sin cambiarlo, compararíamos periodos distintos. |

- **Acción:** pulsar **Generar escenario**. Toast: `Escenario simulado generado`.
- **Qué debe aparecer:** `Solicitudes generadas 200`, `Con resultado 193`, `Entregadas 179`, `Resultados validados 191`, `Notificaciones creadas 193`, `Canceladas / rechazadas 3 / 4`. En `Veredicto del escenario`: `6/6 cumplen meta` y `6/6 mejoran la base`; el subtítulo del veredicto es `01/04/2026 — 01/05/2026 · escenario simulado`.
- **Qué decir:** “Usamos exactamente el mismo motor de indicadores, con semilla fija y el mismo periodo. El escenario se etiqueta `simulado` y se reemplaza por completo en cada generación; las 20 solicitudes reales de abril no se tocan.”

---

### Paso 9 — Reporte TO‑BE y comparación frente a frente (2 min) ★ momento clave

- **Rol:** Dirección.
- **Ruta:** `#/reportes`.
- **Qué hacer:** **Desde** `2026-04-01`, **Hasta** `2026-05-01`, **Datos** = `Simulados`, **Generar reporte**. (El selector `Datos` **no se recuerda** entre pantallas: vuelve a ponerlo en cada una.)
- **Qué debe aparecer:** el aviso `Reporte del escenario simulado: datos generados con semilla fija, etiquetados y aislados de la operación real.` y:
  - `Indicadores con datos 6/6`, `Cumplen la meta 6`, `Solicitudes del periodo 200`.
  - `Tiempo promedio de ciclo 13,5 h` (`Cumple meta`, `Mejor que la base`).
  - `Cumplimiento dentro del plazo 94,8 %` (`Cumple meta`).
  - `Solicitudes perdidas o duplicadas 1,5 %` (`Cumple meta`).
  - `Resultados notificados a tiempo 96,4 %` (`Cumple meta`).
  - `Exámenes urgentes atendidos a tiempo 97,5 %` (`Cumple meta`).
  - `Retrabajo por errores de registro 1,5 %` (`Cumple meta`).
  - `Decisiones del periodo`: `205` registradas, `193` aprobadas, `8` observadas, `4` rechazadas, tasas `3,9 %` y `2,0 %`, tiempo promedio `3,8 h`.
  - `Productividad por usuario`: `Carla Méndez · laboratorio · 187 resultados registrados`.
- **Qué decir:** “Comparemos con el Paso 6, mismo rango y mismo motor: ciclo de 48,0 a 13,5 horas —una reducción del 72 %—, cumplimiento de 60 % a 94,8 %, duplicados de 15 % a 1,5 %, notificación de 53,3 % a 96,4 %, urgentes de 40 % a 97,5 % y retrabajo de 10 % a 1,5 %. Las seis metas del documento se cumplen y las seis mejoran la línea base.”
- **Si preguntan por el aislamiento:** abrir `#/solicitudes` con **Datos** `Reales` y contar 20 + la creada hoy; luego cambiar a `Simulados` y ver 200. O abrir `#/panel` con `Datos=Simulados` para mostrar el aviso `Estás viendo el escenario simulado...`.

---

### Paso 10 — Cierre (1 min)

- Volver a `#/reportes` con `Datos=Reales` y dejar visible la tabla AS‑IS; luego alternar a `Simulados`.
- **Qué decir:** “No hemos traído un Excel con los números bonitos: hemos traído datos migrados del proceso manual y un escenario generado con semilla fija, y hemos medido los dos con el mismo código. La mejora no es una promesa: es una tabla de antes y después con la muestra y la definición de cada indicador en la propia pantalla. Lo que sigue es ejecutar el proceso rediseñado en la clínica y repetir el reporte con datos reales.”

---

### Versión exprés (5 min) si el tiempo aprieta

1. Login Dirección (`Ingresar`).
2. `#/reportes` → `2026-04-01`, `2026-05-01`, `Reales`, **Generar reporte** → 0/6 metas, 48,0 h y 60,0 %.
3. `#/solicitudes` → `HIST-20260401-001` (duplicado) y `HIST-20260401-002` (urgente de 120 h).
4. `#/simulador` → `42 / 200 / 30 / 2026-04-01`, **Generar escenario** → 6/6.
5. `#/reportes` → `Simulados` → 13,5 h, 94,8 %, 1,5 %, 96,4 %, 97,5 %, 1,5 %.
6. Cierre con la frase del Paso 10.


---

## 3. Apéndice técnico (para preguntas del auditorio)

### A. Preguntas frecuentes durante la demo

| Pregunta | Respuesta corta y exacta |
|---|---|
| “¿Los 20 casos son inventados?” | Son registros migrados: `escenario='real'`, ids `hist-sol-001..020`, códigos `HIST-202604…`, eventos `Registro migrado`. Se cargan de forma idempotente en el arranque; si borras la BD, vuelven. |
| “¿Por qué el documento dice 50 % y aquí sale 53,3 %?” | El documento estimó 50 %; los datos migrados tienen 8 notificaciones a tiempo de 15 = 53,3 %. Mostramos el valor calculado y citamos la línea base como ≈50 %. |
| “¿Por qué 200 solicitudes contra 20?” | El histórico real es un mes de operación (20); la simulación usa 200 para que los porcentajes tengan muestra suficiente. Ambos cubren exactamente `2026-04-01` a `2026-05-01`. |
| “¿Se mezclan los datos?” | No. La columna `escenario` solo acepta `real` o `simulated`. Reporte, panel, solicitudes y notificaciones filtran por ese campo y por usuario en sesión. |
| “¿Se puede repetir la simulación?” | Sí: misma semilla `42`, mismos parámetros → mismos 200 registros y mismas cifras. El comando interno es `POST /api/simulador/escenario` con `{semilla:42, n:200, dias:30, desde:"2026-04-01"}`; requiere permiso `config:gestionar`. |
| “¿Por qué aparecen códigos como `result_ready` o `pending`?” | Son identificadores técnicos. La interfaz los traduce (`Resultado disponible`, `Pendiente`). No se cambian porque son la clave de la lógica y de los reportes. |
| “¿Qué pasa si validan dos médicos?” | Se conserva la primera firma; el sistema no sobrescribe una validación anterior. |
| “¿La cola de riesgo salió vacía?” | Porque muestra el estado **actual**; los 20 registros son de abril. Crea una solicitud hoy (Paso 7) y aparecerá con sus horas restantes. |

### B. Máquina de estados que se ve en `Trazabilidad`

`pending` → `in_review` → `approved` | `observed` | `rejected` → `in_progress` → `result_recorded` → `delivered`.

- `observed` → `in_review` (botón **Reenviar a revisión**).
- `cancelled` disponible desde `pending`, `in_review`, `observed`, `approved` e `in_progress`.
- La validación médica no cambia el estado: añade la firma y el badge `Validado`.
- Etiquetas visibles: `Pendiente`, `En revisión`, `Aprobada`, `Observada`, `Rechazada`, `En ejecución`, `Resultado registrado`, `Entregada`, `Cancelada`.
- Acciones de la cronología: `Solicitud creada`, `Cambio de estado`, `Decisión registrada`, `Resultado registrado`, `Resultado validado`, `Registro migrado`.

### C. Definiciones que el auditorio puede leer en la propia tabla

- `ciclo_horas`: promedio de horas entre creación y registro del resultado, sobre solicitudes con resultado.
- `cumplimiento_pct`: porcentaje de resultados registrados dentro del SLA congelado al crear la solicitud.
- `duplicados_pct`: porcentaje de solicitudes canceladas antes de aprobación; representación digital del papel perdido o duplicado.
- `notificacion_pct`: porcentaje de resultados notificados dentro de las 2 h configuradas.
- `urgentes_pct`: porcentaje de urgentes con resultado que cumplieron su SLA de 4 h.
- `retrabajo_pct`: porcentaje de solicitudes creadas como repetición de otra anterior.
- La tabla `IndicadoresTabla` incluye columna `Muestra`: 15 para ciclo/cumplimiento/notificación, 20 para duplicados/retrabajo, 5 para urgentes en el escenario real.

### D. Rutas y atajos

| Ruta hash | Pantalla | Permiso de entrada |
|---|---|---|
| `#/panel` | Panel de control | `panel:ver` |
| `#/solicitudes` | Bandeja de solicitudes | `solicitudes:ver` |
| `#/solicitudes/<id>` | Detalle y trazabilidad | `solicitudes:ver` |
| `#/aprobaciones` | Cola de revisión | `aprobaciones:crear` |
| `#/resultados` | Registro y validación | `resultados:registrar` o `resultados:validar` |
| `#/actividades` | Actividades del proceso | `actividades:ver` |
| `#/reportes` | Reportes de desempeño | `reportes:ver` |
| `#/simulador` | Simulador de mejoras | `config:gestionar` |
| `#/procesos` | Procesos documentados | ninguno |
| `#/notificaciones` | Bandeja personal | `notificaciones:ver` |

### E. Comprobación rápida antes de salir a presentar

```bash
cd api
go test ./... -count=1
cd ../web
npm run build
```

Y, con la BD existente, verificar que el reporte real de abril sigue dando `20 / 15 / 15 / 3` y `48,0 / 60,0 / 15,0 / 53,3 / 40,0 / 10,0`. Si el simulador ya se ejecutó con otros parámetros, vuelve a generarlo con `42 / 200 / 30 / 2026-04-01` antes del Paso 9.

