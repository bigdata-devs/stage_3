# CONTEXT.md — Por qué el Stage 3 se organiza así

Documento interno, en español (ver `CLAUDE.md` §2.1 sobre idiomas). No es un entregable evaluable:
existe para que cualquier persona del equipo, o cualquier agente de IA que entre a trabajar, entienda
en 5 minutos el contexto y no repita decisiones ya tomadas.

## 1. De dónde venimos

Stage 2 convirtió la capa de datos del Stage 1 en tres microservicios en Go (Ingestion, Indexing,
Search) coordinados por un Control Module, todo en **una sola máquina**. Se hizo con 5 agentes de
IA distintos (uno por persona, sin contexto compartido). La auditoría de cumplimiento del Stage 2
(`Instructions/Stage_2_Compliance_Audit.md`) encontró fallos de **integración**, no de
programación: una pieza (el lector de búsqueda de MongoDB) estaba documentada en
`docs/mongodb.md` pero nunca llegó a subirse al repositorio, y un merge posterior pisó el punto de
entrada de Ingestion que sí cumplía el contrato OpenAPI. Cada agente, por separado, hizo bien su
parte; lo que faltó fue alguien con la vista completa del sistema.

## 2. Qué pide el Stage 3

El enunciado (`Instructions/stage_3_instructions.md`) pide pasar de una casa a varias casas
conectadas por red: al menos dos instancias de cada servicio en máquinas físicas distintas,
cualquier trabajador intercambiable entre los tres oficios, descubrimiento automático de servicios,
**dos diseños distribuidos que difieran arquitectónicamente** (no solo en número de réplicas),
comparados con benchmarks pareados, y pruebas de caos (apagar nodos a propósito) comprobando por
separado disponibilidad e integridad de los datos. Al final hay que **recomendar uno de los dos
diseños** con la evidencia medida, sus límites y qué cambiaría la decisión. Se entrega informe PDF,
repositorio, vídeo de 4–7 min y hay defensa oral individual.

**Objetivo del equipo:** la máxima nota posible. La nota son cinco bloques del 20 %: arquitectura
y vídeo, calidad del código, informe, experimentos, y defensa individual. El enunciado avisa de que
ninguna tecnología ni arquitectura de ejemplo puntúa por sí sola: puntúa lo que se demuestra con
evidencia y la calidad de la comparación. La lista completa de requisitos está en `CLAUDE.md` §3.2.

## 3. La decisión: un solo "cerebro", varias "manos"

**Decisión (registrada en `DECISIONS.md` #1, 2026-11-13):** una sola cuenta de Claude escribe todo
lo que es código, configuración de despliegue, scripts de benchmark/caos y el borrador del informe.
El resto del equipo se reparte en dos papeles de apoyo que no tocan el repositorio de código.

### Por qué no repartir el código entre varios agentes
1. **Casi todo cambio del Stage 3 cruza los cuatro servicios a la vez** (lease de tareas, registro
   en el discovery, comprobación de "estoy listo", oficio por configuración). Las fronteras limpias
   del Stage 2 ("tú Ingestion, yo Search") ya no existen.
2. **Ya vivimos el problema contrario.** La auditoría del Stage 2 es la prueba de lo que pasa con 5
   agentes sin contexto común.
3. **La comparación A vs B solo vale si es justa**: mismo corpus, mismo tokenizer, mismas preguntas,
   mismo formato de logs y de run IDs en los dos diseños. Una sola persona lo garantiza; con cinco,
   todos tendrían que acordarse siempre.
4. **La evidencia trazable puntúa en el informe.** Quien escribió el código y los scripts es quien
   mejor sabe qué ejecución demuestra cada afirmación.

### Por qué no basta con que esa persona haga todo sola
- **El laboratorio no es negociable.** Hacen falta varios ordenadores físicos encendidos a la vez
  (mínimo 2 por servicio, 4–5 nodos en total). Eso requiere gente presente, no más código.
- **Hay muchas ejecuciones**: benchmarks pareados (base + ≥3 configuraciones × 2 diseños ×
  repeticiones) más las pruebas de caída (1 nodo, 2–3 nodos, restaurar, en cada diseño). Montar y
  desmontar el clúster en cada sesión necesita manos, no solo un agente.
- **Una revisión independiente sube nota.** La auditoría del Stage 2 encontró justo lo que bajaba la
  nota; un segundo par de ojos que no escribe código es la mejor protección barata contra eso.

## 4. Los tres roles

| Rol | Personas | Hace | No hace |
|---|---|---|---|
| 🧠 **Integrador** | 1 | Único que escribe código, despliegue, scripts y borrador del informe. Lleva `PLAN.md` y usa `CLAUDE.md` como reglas de operación | — |
| 🔧 **Laboratorio** | 2 | Inventario de máquinas y red (desde el día 1), despliegan con `RUNBOOK.md`, provocan las caídas, suben resultados crudos a `results/`, graban el vídeo | No tocan código; si algo falla, lo anotan en el Inbox de `PLAN.md` |
| 🔍 **Auditoría** | 2 | Mantienen `docs/requirements_matrix.md` (requisito del enunciado → evidencia), despliegan desde el README en limpio para comprobar que es reproducible, revisan diagramas e informe | No tocan código; solo Inbox |

**Asignación actual (2026-11-13):**
- 🧠 **Integrador: Tomás Santana**, con **Javier Ruano** como relevo. Se turnan cuando a uno se le
  acaba el cupo de su cuenta Pro, **nunca trabajando a la vez**. Cada uno trabaja en su propio
  ordenador, por eso todo se sube a GitHub al cerrar cada subtarea y el relevo sigue el protocolo
  de `PLAN.md`.
- 🔧 **Laboratorio: Alejandro Delgado y Carlos Montesdeoca.**
- 🔍 **Auditoría: Aythami Lorenzo.**

Laboratorio y Auditoría se repartieron por sorteo el 2026-11-13: dos en Laboratorio, porque hay
que mover unas cinco máquinas cada miércoles, y una en Auditoría. Mientras Tomás es el Integrador,
Javier puede ayudar en Auditoría, pero nunca auditando código que haya escrito él mismo.

**Para la defensa individual:** este reparto le da a cada persona algo propio que contar — el
código y la arquitectura, el clúster y las pruebas de caos, o la verificación de requisitos.

## 5. Cómo se coordina el equipo sin perder contexto

- **`PLAN.md` es la única fuente de verdad** sobre el estado del proyecto. Si algo no está ahí, no
  está decidido.
- **`DECISIONS.md`** registra cada decisión de diseño importante, con alternativas consideradas y
  por qué, para que cualquiera pueda entenderla y defenderla sin tener que reconstruirla.
- **El Inbox de `PLAN.md`** es el único canal por el que Laboratorio y Auditoría aportan algo que
  el Integrador procesa luego.
- Reunión corta cada semana y después de cada sesión de laboratorio, para repasar Inbox y avances.
- Las decisiones grandes se explican al grupo **antes** de implementarlas.

## 6. Riesgo conocido: todas las cuentas son Pro, ninguna Max

Confirmado (`DECISIONS.md` #2): nadie en el equipo tiene plan Max. El Integrador se quedará sin
cupo durante alguna sesión larga, con total seguridad. Por eso el relevo entre cuentas no es un
plan B hipotético sino el modo de funcionar esperado, y exige que `PLAN.md` y `DECISIONS.md` estén
siempre correctos y al día — son lo único que la siguiente cuenta tiene para continuar sin repetir
ni saltarse trabajo. El protocolo exacto de relevo está en `PLAN.md`. Nunca dos cuentas escribiendo
código a la vez.

## 7. Hardware

- **Unas 5 máquinas del laboratorio, solo en las sesiones de los miércoles.** El enunciado pide
  que el despliegue, los experimentos y el vídeo se hagan en el laboratorio con el hardware
  asignado, así que las ejecuciones oficiales y el vídeo se hacen allí. Cada miércoles cuenta:
  hay que llegar con todo ensayado. Al arrancarlas se puede elegir Windows o Linux: **se arranca
  siempre en Linux** (`DECISIONS.md` #6).
- **Lo que se guarda en ellas se borra al reiniciar.** Cada miércoles el clúster empieza vacío y
  los resultados hay que sacarlos al terminar cada ejecución (`DECISIONS.md` #9).
- **Los 5 portátiles del equipo (Windows + Docker Desktop)** sirven para desarrollar y para ensayar
  el despliegue en varias máquinas entre miércoles. Uno actúa en el laboratorio de generador de
  carga (k6) y de copia local de los libros, para que la carga no comparta máquina con los
  servicios que se miden y para que la copia no se borre ni se apague (`DECISIONS.md` #8).
- Con Windows + Docker Desktop, los contenedores viven dentro de una máquina virtual (WSL2) y no
  se ven directamente desde otros ordenadores. Las restricciones técnicas que esto impone están en
  `CLAUDE.md` §1.

## 8. Carpetas intocables

`stage_1/` y `stage_2/` son repositorios cerrados y ya evaluados. El trabajo con Claude Code para
Stage 3 se hace con el directorio abierto en `Proyecto` (la carpeta que contiene los tres stages),
para poder consultar el contexto de Stage 1/2 sin cambiar de sesión — pero eso nunca autoriza a
escribir en ellos. Ver `CLAUDE.md` §0 para la regla exacta.
