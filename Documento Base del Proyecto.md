# Documento Base del Proyecto
## Arquitectura Empresarial – Clínica San Pedro
### Información extraída y consolidada del PDF original

---

## Propósito de este documento

Consolidar toda la información relevante del PDF **Arquitectura_Empresarial_Clinica_San_Pedro.pdf** en un solo documento de trabajo, para que el equipo no tenga que revisar el PDF repetidamente y pueda complementarlo con el documento de definición del proceso y mejora.

Este documento es la **base de referencia**. El documento complementario (Definición del Proceso y Mejora) se apoya en esta información.

---

## 1. Contexto general

El PDF presenta la arquitectura empresarial de la **Clínica San Pedro** organizada en cuatro capas:

1. **Negocio:** roles, procesos, eventos y servicios.
2. **Datos:** información que se crea, almacena y usa en la atención.
3. **Aplicaciones:** sistemas que soportan cada proceso.
4. **Tecnología:** servidores, redes, comunicaciones y seguridad.

La arquitectura define la estructura y los procesos de la organización y orienta la gestión hacia los objetivos del negocio.

---

## 2. Arquitectura de negocio

### 2.1 Roles internos y el paciente

| Rol | Procesos que ejecuta | Servicio que genera |
|---|---|---|
| Recepcionista | Agendar cita, Registrar paciente | Cita médica |
| Médico | Atender consulta, Gestionar historia clínica, Solicitar exámenes, Emitir receta | Atención médica |
| Personal de laboratorio | Realizar exámenes, Registrar resultados, Emitir resultados | Servicio de laboratorio; Entrega de resultados |
| Farmacéutico | Verificar receta, Dispensar medicinas | Servicio de farmacia |
| Área de facturación | Gestionar facturación | Ninguno: cierra el ciclo de atención |
| Paciente (destinatario) | Recibe los servicios | — |

### 2.2 Eventos que inician el trabajo

| Evento | Proceso que inicia |
|---|---|
| Cita solicitada | Agendar cita |
| Paciente llegó | Atender consulta |
| Examen solicitado | Realizar exámenes |
| Resultado listo | Emitir resultados |

### 2.3 Objetos de información

| Objeto | Dónde se usa o crea |
|---|---|
| Historia clínica | Usada en Atender consulta y Gestionar historia clínica (objeto central) |
| Receta | Creada en Emitir receta y revisada en Verificar receta |
| Resultado de examen | Creado en Registrar resultados |
| Factura | Generada en Gestionar facturación |

### 2.4 Recorrido del paciente

Orden de atención de la cita a la factura:

1. **Cita:** recepción agenda la cita y registra al paciente.
2. **Llegada:** el paciente se presenta.
3. **Consulta:** el médico atiende.
4. **Exámenes:** el médico solicita exámenes.
5. **Resultados:** el laboratorio entrega los resultados.
6. **Receta:** el médico emite la receta.
7. **Medicina:** el farmacéutico dispensa el medicamento.
8. **Factura:** facturación cierra el cobro.

---

## 3. Arquitectura de datos

### 3.1 Fuentes de datos

- Sistema de citas.
- Historia clínica electrónica.
- Sistema de laboratorio.
- Sistema de farmacia.
- Sistema de facturación.

### 3.2 Almacén central

- Datos de pacientes.
- Historias clínicas.
- Recetas y resultados.
- Facturas y pagos.

### 3.3 Subconjuntos de datos

- Atenciones.
- Exámenes.
- Finanzas.
- Inventario de medicinas.

### 3.4 Usuarios de los datos

| Usuario | Uso principal |
|---|---|
| Médicos | Consulta clínica |
| Recepción | Agenda |
| Dirección | Reportes |

### 3.5 Gobierno de datos

- La historia clínica solo la ven los roles autorizados.
- Se realizan copias de seguridad periódicas.
- Los datos se conservan según la normativa de salud.

> **Nota del PDF:** este contenido fue propuesto por el grupo como complemento al archivo original. Debe verificarse con el docente.

---

## 4. Arquitectura de aplicaciones

Cada aplicación debe responder a un proceso del negocio.

| Aplicación | Proceso que soporta | Usuario principal |
|---|---|---|
| Sistema de citas | Agendar cita, Registrar paciente | Recepcionista |
| Historia clínica electrónica | Atender consulta, Gestionar historia clínica, Emitir receta | Médico |
| Sistema de laboratorio | Realizar exámenes, Registrar y emitir resultados | Personal de laboratorio |
| Sistema de farmacia | Verificar receta, Dispensar medicinas | Farmacéutico |
| Sistema de facturación | Gestionar facturación | Área de facturación |
| Portal del paciente (opcional) | Consultar citas y resultados | Paciente |

> **Nota del PDF:** este contenido fue propuesto por el grupo como complemento al archivo original. Debe verificarse con el docente.

---

## 5. Arquitectura tecnológica

### 5.1 Infraestructura

- Servidor o nube para el sistema.
- Almacenamiento.
- Equipos en recepción, consultorios, laboratorio y farmacia.

### 5.2 Redes

- Conmutador (switch).
- WiFi en las áreas.
- Conexión entre recepción, laboratorio y farmacia.

### 5.3 Comunicaciones

- Módem y enlace de internet.
- Telefonía.
- Acceso remoto para resultados y citas.

### 5.4 Seguridad y respaldo

- Firewall.
- Antivirus.
- Copias de seguridad.
- Capacitación del personal.

---

## 6. Relación entre capas

Ejemplo del PDF: el paciente solicita una cita.

| Capa | Qué ocurre |
|---|---|
| Negocio | Cita solicitada → Recepcionista agenda la cita |
| Datos | Se guarda la cita y los datos del paciente |
| Aplicaciones | Sistema de citas registra y muestra la agenda |
| Tecnología | Servidor, red WiFi y equipo de recepción la sostienen |

> **Nota del PDF:** relaciones entre capas según el esquema de la Semana 10. Ejemplo propuesto por el grupo.

---

## 7. Conclusiones del PDF

- La arquitectura de negocio muestra cómo se organiza la atención: roles, procesos y servicios.
- La historia clínica es el objeto central que conecta los procesos clínicos.
- Cada capa responde a la anterior: los datos sirven a los procesos, las aplicaciones usan los datos y la tecnología sostiene las aplicaciones.
- Cada aplicación debe responder a un proceso; si no, es gasto sin valor.

> **Nota del PDF:** Negocio es contenido del archivo original. Datos, aplicaciones y tecnología son propuesta complementaria del grupo, a validar con el docente.

---

## 8. Resumen ejecutivo de la arquitectura

| Capa | Contenido clave |
|---|---|
| Negocio | 5 roles internos, 11 procesos, 4 eventos, 4 objetos de información, recorrido del paciente en 8 pasos |
| Datos | 5 fuentes, 4 conjuntos en almacén central, 4 subconjuntos, 3 tipos de usuarios, gobierno de datos |
| Aplicaciones | 5 sistemas obligatorios + 1 portal opcional |
| Tecnología | Infraestructura, redes, comunicaciones, seguridad y respaldo |

---

## 9. Lo que este documento NO cubre (y se completó en el documento complementario)

Este documento es **descriptivo**: muestra cómo está organizada la clínica. No incluye:

- Problemas identificados en los procesos.
- Proceso organizacional seleccionado para el proyecto.
- Flujo AS-IS detallado del proceso.
- Flujo TO-BE con el sistema.
- Definición formal de solicitudes y aprobaciones.
- Indicadores con fórmula.
- Línea base y metas de mejora.
- Método de demostración de mejora.

Todo eso se desarrolla en el documento **"Definición del Proceso y Mejora"**, que se complementa con este.

---

## 10. Correspondencia con los módulos del sistema

| Módulo del sistema | Información del PDF que lo alimenta |
|---|---|
| 1. Gestión de usuarios | Roles: recepción, médico, laboratorio, farmacia, facturación |
| 2. Gestión de procesos | Procesos, eventos y objetos de información |
| 3. Gestión de actividades | Procesos descomponibles en actividades por rol |
| 4. Gestión de solicitudes | Citas, exámenes, recetas y facturas como solicitudes |
| 5. Gestión de aprobaciones | Verificación de receta, emisión de resultados, autorización de exámenes |
| 6. Gestión de indicadores | Tiempos, cumplimiento y productividad (a definir) |
| 7. Reportes | Reportes a dirección mencionados en la capa de datos |
| 8. Panel de control | Visualización de indicadores y estado de procesos |

---

**Fin del documento base.**