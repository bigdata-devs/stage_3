# PLAN.md — Estado del Stage 3

Fuente única de verdad del estado del proyecto. Leer siempre desde "Tarea inmediata" antes de
empezar a trabajar. Ver reglas de uso en `CLAUDE.md` §5.6. Idioma: español (documento interno).

**Objetivo final:** entregar todo lo que pide el enunciado, demostrado con evidencia trazable, para
obtener la máxima nota. La lista completa de requisitos evaluables está en `CLAUDE.md` §3.2; cada
tarea de este plan existe para cubrir alguno de ellos. Si una tarea no cubre ningún requisito, no
se hace.

---

## Tarea inmediata

**Hoy, domingo 2026-12-13, es la entrega.** La auditoría final contra el enunciado (A2, 2026-12-13)
no encontró requisitos sin cubrir; sus arreglos de documentación están hechos. Falta, en este orden:

1. **Que el profesor pueda abrir el repositorio** (A3, decisión del equipo): `stage_3` es privado y
   sus Releases, con los logs grandes, también. Invitarle como colaborador de lectura se puede hacer
   ya; hacerlo público, solo cuando GitHub confirme que borró de su caché los commits con los DNI.
2. ~~**El vídeo** (P4)~~: hecho el 2026-12-13, https://youtu.be/PJhArROMlWI. El enlace y los minutos
   de cada escena están en el informe y en el README, y la matriz está entera en ✅.
3. **A3:** Tomás sube `docs/report/report-submission.pdf`, ya compilado con el enlace y los DNI. Lo
   ignora Git y está en el portátil de Javier: Javier se lo pasa, o Tomás lo compila con su propio
   `students.tex` (`latexmk -pdf -jobname=report-submission report.tex` desde `docs/report/`).

El calendario de abajo es el que se siguió hasta la entrega; queda como registro.

**Entrega: domingo 2026-12-13.** El laboratorio se puede usar fuera de la sesión de los miércoles
(2 h). Plan acordado el 2026-12-02 y cambiado el 2026-12-03 (S1 al lunes 7) y el 2026-12-04 (S2
también el lunes 7, tras la S1), decidido por Tomás:

| Día | Trabajo |
|---|---|
| Mié 2 | Resultados del laboratorio (hecho); Diseño B con MongoDB troceado (#3) y Garage sin replicar (#26) |
| Jue 3 | S1 prevista, **no se hizo**; relevo a Tomás y nuevo calendario |
| Jue 3 – Dom 6 | Diseño B y su ensayo en el portátil (Tomás, Integrador) |
| **Lun 7, mañana** | **S1 (~2 h): Diseño A completo** con replica set: despliegue, matriz nodo×tarea, trazas de descubrimiento, una caída de prueba, claves SSH (Javier, como Laboratorio, con su portátil). **Después, S2 (~1–2 h): Diseño B:** despliegue, colocación del índice, matriz, traza, una caída (Tomás, con su portátil) |
| Lun 7 tarde – Mar 8 | Arreglos de lo que salga en la S1 y la S2; herramientas de experimentos, caídas e integridad; sexto ordenador; paquete |
| **Mié 9** | **Ensayo en el laboratorio (12:30–16:30):** el sexto ordenador, las herramientas, la prueba corta de clientes y lo que haya que repetir de la S1 o la S2 |
| **Jue 10** | **S3 (14:30–18:30, sin margen: a las 18:30 el aula tiene clase y se reinician los equipos): experimentos emparejados A y B** (base y 3 configuraciones de escala), caídas de 1 y 2–3 nodos con integridad, **vídeo** (#28) |
| Vie 11 | **Reserva de laboratorio (desde las 12:30), necesaria:** lo que falte del B (al ritmo del ensayo, su base, C3, F2 y F3); análisis y gráficas |
| Sáb 12 | Informe final, README, vídeo subido |
| Dom 13 | Entrega |

**Huecos del laboratorio L1-2** para el grupo 41 (horarios del aula y del grupo, curso 2026-27,
1.er semestre, recibidos el 2026-12-04). El horario del aula no recoge otras reservas: antes de
cada sesión, comprobar que el aula sigue libre.

| Día | Huecos |
|---|---|
| Lun 7 | 8:30–14:30: la clase de OH es nuestra (el grupo 42 la da de 11:30 a 14:30 y podemos seguir allí). Tarde libre desde 14:30 |
| Mar 8 | 8:30–9:30; 14:30–21:30 (el grupo 41 tiene ASO de 11:30 a 14:30) |
| Mié 9 | 12:30–14:30, la clase de BD; 14:30–16:30; 17:30–21:30 |
| Jue 10 | 14:30–18:30 (el grupo 41 tiene clase hasta las 14:30; de 18:30 a 20:30 el aula tiene clase y se reinician los equipos, y el hueco de 20:30 a 21:30 no compensa) |
| Vie 11 | 12:30–21:30 |

### Reparto hasta la entrega (`DECISIONS.md` #27)

Cada tarea dice quién la hace y tres cosas:
- **Entra si:** lo que hay que comprobar en el repo antes de empezarla. Si no se cumple, no se
  empieza: se anota en el Inbox y se avisa a quien tenía la tarea anterior.
- **Hecha si:** lo que hay que comprobar al acabarla.
- **Pasa a:** a quién se avisa al acabar, por el grupo del equipo.

El Integrador marca sus tareas aquí. Laboratorio y Auditoría apuntan "Hecho: <tarea>" en el Inbox,
y el Integrador las marca. Los cinco van a todas las sesiones de laboratorio. Dirige cada sesión el
Integrador del momento (Tomás o Javier, según el relevo) con su Claude: pone los comandos de cada
máquina en el documento de Google compartido y le pasa a Claude las salidas que los demás pegan
allí. El resto atiende una máquina cada uno (#27, cambio del 2026-12-08).

**Cadena principal, en este orden:**

- [x] **E1. Diseño del experimento** (Fase 4, "antes de medir"). Lo hace Tomás. Hecha el
  2026-12-04: `DECISIONS.md` #28.
  - Entra si: el B está ensayado en el portátil (hecho, #3).
  - Hecha si: está en `DECISIONS.md` y lo ha aprobado Tomás. Tiene que incluir la pregunta, la
    carga, la base y 3 configuraciones de escala, las métricas de §4.2, el calentamiento, la
    ventana de medida y las repeticiones, y los escenarios de fallo con su límite y su
    restauración.
  - Pasa a: Tomás (E2), y Alejandro y Carlos (guion del vídeo).
- [x] **E2. Herramientas del experimento** (2026-12-04; probadas en el portátil con la base común,
  la búsqueda leyendo de MongoDB; probadas contra A y B en el ensayo E4c, 2026-12-05). Lo hace Tomás.
  Son cinco: la carga de búsquedas, el muestreo por máquina, la sonda de frescura, el lanzador
  de caídas con su línea de tiempo y la conciliación de integridad.
  - Entra si: E1 está hecha.
  - Hecha si: cada herramienta está fusionada y probada en el portátil contra los dos diseños.
  - Pasa a: Tomás (E4).
  - Va en 7 PR (el 4 partido en dos y el 5 en tres), en este orden:
    - [x] 1, el fichero de carga y k6 (2026-12-04, #28 "Implementación, PR 1");
    - [x] 2, la sonda de frescura en `control -batch` (2026-12-04, #28 "Implementación, PR 2");
    - [x] 3, el muestreo por máquina y contenedor (2026-12-04, #28 "Implementación, PR 3");
    - [x] 4a, `fault.sh` (2026-12-04, #28 "Implementación, PR 4a");
    - [x] 4b, la conciliación de integridad (`control -reconcile`, 2026-12-04, #28 "Implementación, PR 4b");
    - [x] 5a, el director de bloques (`scripts/block.sh`, 2026-12-04, #28 "Implementación, PR 5a");
    - [x] 5b, la línea de tiempo y el resumen de las caídas, en el portátil (`cmd/runreport`, 2026-12-04, #28
      "Implementación, PR 5b");
    - [x] 5c, en `cmd/runreport`: el resumen de escala (media de las 3 repeticiones con su intervalo,
      capacidad con garantía, coste por capacidad, ley de Little) y los recursos por ventana
      (2026-12-04, #28 "Implementación, PR 5c").
- [x] **E3. Sexto ordenador** (#22; 2026-12-05). Lo hace Tomás, en el repo.
  - Entra si: nada.
  - Hecha si: el fichero de clúster tiene su tipo de máquina, y el paquete le lleva los libros y
    los sirve sin Go, probado en el portátil.
  - Pasa a: Alejandro y Carlos, que lo montan en el ensayo del miércoles (L4).
  - Va en 2 PR:
    - [x] 3a, el tipo de máquina `loadgen`, con el espejo en contenedor, Consul, `control` y el
      `sampler` (2026-12-04, #22 "Implementación, PR 3a");
    - [x] 3b, el paquete le lleva los libros (`mirror.tar.gz`) y sus imágenes (`corpus`, `control`,
      `consul`, `sampler`, `grafana/k6:2.4.0`), y `fetch.sh` acepta `loadgen` (2026-12-05, #22
      "Implementación, PR 3b").
- [x] **E4. Sección de la S3 en `RUNBOOK.md` y ensayo de los dos diseños en el portátil**
  (2026-12-05). Lo hace Tomás.
  - Entra si: E2 y E3 están hechas.
  - Hecha si: el ensayo completo de la S3 termina sin fallos abiertos.
  - Pasa a: Alejandro y Carlos (S3).
  - En tres pasos:
    - [x] E4a, `node.sh pause`/`resume`, para bajar de configuración sin apagar el MongoDB de la
      máquina, y los ficheros de una sola máquina con el sexto ordenador (2026-12-05, #28
      "Implementación, E4a");
    - [x] E4b, la sección de la S3 en `RUNBOOK.md` (2026-12-05, #28 "Implementación, E4b");
    - [x] E4c, el ensayo de los dos diseños en el portátil siguiendo esa sección, con un PR por
      cada arreglo (2026-12-05, #28 "Implementación, E4c"). Arreglos:
      - [x] el `503 index_not_loaded` que el gateway reintenta (#18 "Ampliación");
      - [x] `collect.sh` envía solo lo de cada máquina, y en `RUNBOOK.md` se envía también desde
        el sexto ordenador y se explican el `Exit 103` de k6 y su tiempo de cierre.

**Laboratorio y arreglos, en este orden:**

- [x] **L0. Etiqueta `lab-2026-12-07-2` y paquete del B.** Lo hace Tomás, el fin de semana. Hecha
  el 2026-12-04: etiqueta en `d8c60a0`, paquete de 448 MB en el USB, comprobado con sus SHA-256.
  - Entra si: el cambio de la S2 al lunes está fusionado en `main`.
  - Hecha si: la etiqueta está subida y `dist/lab-2026-12-07-2/` construido en su portátil y
    copiado a un USB.
  - Pasa a: Tomás (L2).
- [x] **L1. S1, lunes 7 por la mañana: Diseño A.** La dirige Javier; el paquete sale de su
  portátil. Hecha el 2026-12-07 (`0299c3c`): las tres ejecuciones con su README, los relojes en el
  inventario y los fallos en el Inbox. `fault-a` quedó sin carga: la caída con ingesta e indexación
  en marcha queda pendiente para el A (Inbox).
  - Entra si: se cumple la lista "Before leaving home" de `RUNBOOK.md`, "Third lab session".
  - Hecha si:
    - los tres `results/lab-2026-12-07-*-a` están en el portátil de Javier, aceptados, con su
      README;
    - los relojes están en el inventario;
    - los fallos están en el Inbox.

    Los sube a `main` esa misma tarde.
  - Pasa a: Tomás (L2), en el momento, en el aula.
- [x] **L2. S2, lunes 7, justo después de la S1: Diseño B.** La dirige Tomás; el paquete sale de su
  portátil. Hecha el 2026-12-07: `results/lab-2026-12-07-design-b/`, `-discovery-b/` y `-fault-b/`,
  con su README; los hallazgos, en el Inbox.
  - Entra si:
    - la S1 hizo su último `accept`;
    - L0 está hecha;
    - se cumple la lista previa de `RUNBOOK.md`, "Fourth lab session".
  - Hecha si: los tres `results/lab-2026-12-07-*-b` están en `main`, con su README, y los fallos
    en el Inbox.
  - Pasa a: Tomás (L3).
- [x] **L3. Lunes por la tarde y martes 8: arreglos de la S1 y la S2, y etiqueta `lab-2026-12-09`.**
  Lo hace Tomás. Hecha el 2026-12-08: etiqueta `lab-2026-12-09` en `8bc801a`, que incluye los PR
  #60–#63, #66 y #67 y `31d007e` (los hilos por trabajadora, A1); paquete de 739 MB construido y
  copiado al USB, comprobado con sus SHA-256.
  - Entra si: L1 y L2 están hechas.
  - Hecha si:
    - el Inbox de los dos diseños está procesado;
    - los desfases de reloj están en #3;
    - las revisiones de fin de las Fases 2 y 3 están hechas;
    - la etiqueta está subida y el paquete construido, con las herramientas de E2 que estén
      listas.
  - Pasa a: Alejandro y Carlos (L4).
  - En seis pasos, propuestos el 2026-12-07, con un PR cada uno:
    - [x] 1, dos arreglos de scripts del Inbox (2026-12-07): `collect.sh send` rechaza un nombre
      de máquina cuya IP no es de ese ordenador, y `trace_discovery.sh` toma la etiqueta y el
      commit del `manifest.txt` del paquete cuando no hay repositorio git;
    - [x] 2, comprobar en el código las dos explicaciones "probables" de `fault-b` (2026-12-07): se
      confirman las dos, sin cambios de código (#16 y #18, notas del laboratorio);
    - [x] 3, decidir si se baja `electionTimeoutMillis` (2026-12-07): se queda en 10 s (#3);
    - [x] 4, procesar el resto del Inbox (2026-12-07): las notas del laboratorio en #3, #16, #18,
      #26 y #28, los desfases de reloj en #3, el vigilante de búsquedas en `RUNBOOK.md` §6 y
      `fault-a` con carga en L4;
    - [x] 5, las revisiones de fin de las Fases 2 y 3 (2026-12-07): las dos fases cerradas, y sus
      huecos en L4, A2 y la Fase 4;
    - [x] 6a, el guion del ensayo del miércoles (2026-12-08): sección "Rehearsal lab session" en
      `RUNBOOK.md` y la regla de la prueba corta de niveles de clientes en #28, para que la
      etiqueta los lleve;
    - [x] 6, la etiqueta `lab-2026-12-09` y su paquete (2026-12-08): etiqueta en `8bc801a`,
      paquete en `dist/lab-2026-12-09/` y en el USB (`D:\dist\lab-2026-12-09`).
- [x] **L4. Miércoles 9, 12:30–16:30: ensayo en el laboratorio.** Lo dirige el Integrador del
  momento; Alejandro y Carlos atienden máquinas, como el resto. **Hecho el 2026-12-09** (dirigió
  Tomás): `lab-2026-12-09-a-load`, `-a-levels`, `-a-f1`, `-a-f1-2` y `-b-load`, con `pc-1426` como
  sexto ordenador. Niveles `1,25,100,200` y lo aprendido, en #28 ("Ensayo del 2026-12-09"); sus
  cuatro fallos, arreglados en L5. Sus `results/` están en `main` con README y `clocks.txt`; los 17
  ficheros de más de 25 MB, en la Release `lab-2026-12-09` (#28, "Logs grandes"); el inventario
  tiene la sesión y `pc-1426`.
  Guion: `RUNBOOK.md`, "Rehearsal lab session (2026-12-09)".
  - Qué se hace:
    - montar el sexto ordenador;
    - probar las herramientas con un bloque de un diseño;
    - la prueba corta que fija los niveles de clientes (#28);
    - comprobar que el resumen de cada bloque saca la tabla de hilos por trabajadora (§2.1, PR #62),
      que es su primera evidencia en el laboratorio;
    - repetir lo que haya fallado en la S1 o la S2: **`fault-a` con carga**, la caída de una
      máquina del A con ingesta e indexación en marcha (§5.1), que en la S1 se hizo solo con
      búsquedas (`results/lab-2026-12-07-fault-a/`). Si el bloque F1 del A sale bien en el ensayo,
      ya lo cubre.
  - Entra si: la etiqueta `lab-2026-12-09` existe y E3 está hecha.
  - Hecha si: sus `results/` están en `main`, los niveles de clientes están en #28 y los fallos en
    el Inbox.
  - Pasa a: Tomás.
- [x] **L5. Arreglos del ensayo y etiqueta para la S3.** Lo hace Tomás. **Hecha el 2026-12-09**
  (PR #75): permisos de `dist/`, envío de logs por ventana y comprimido, `fault.sh` ejecutable,
  aviso de `block.sh`, ficheros del clúster con `pc-1426`, y el `RUNBOOK.md` del jueves como una
  cola con horas y el viernes de reserva. Etiqueta `lab-2026-12-10` en `cce11a9`; paquete en
  `dist/lab-2026-12-10/` y en el USB (`D:\dist\lab-2026-12-10`, comprobado). El guion del vídeo
  graba el sexto ordenador con el móvil, para no cargar su CPU.
  - Entra si: L4 y E4 están hechas.
  - Hecha si: el Inbox está procesado y la etiqueta subida con el paquete construido.
  - Pasa a: todos (S3).
- [x] **L6. S3, jueves 10, 14:30–18:30 (sin margen: a las 18:30 el aula tiene clase):
  experimentos emparejados, caídas, integridad y vídeo.** Una cola con horas en `RUNBOOK.md`
  ("Fifth lab session"); al ritmo del ensayo llega hasta `b-f1`. La dirige el Integrador del momento; Alejandro y Carlos se
  encargan del vídeo (P4). **Hecha el 2026-12-10** (14:30–21:00): los 8 bloques del A y 6 del B,
  en `results/lab-2026-12-10-*`, con el vídeo grabado. Faltaron `b-f2` y `b-f3`, que pasaron a L7.
  - Entra si: L5 está hecha y el guion del vídeo está listo.
  - Hecha si: todas las ejecuciones previstas en #28 están en `main`, con su README, y el vídeo
    está grabado.
  - Pasa a: Tomás (A1) y Aythami (reproducción).
- [x] **L7. Viernes 11, desde las 12:30: sesión de reserva**, para los números de la cola del
  jueves que no se hicieron y para repetir lo que haya fallado (`RUNBOOK.md`, "Reserve lab
  session"). La dirige el Integrador del momento. **Hecha el 2026-12-11** (09:15–10:45, solo el
  B): `lab-2026-12-11-b-load`, `-b-f2`, `-b-f3` (con la comprobación final) y la prueba límite
  opcional `-b-f4`. Los resultados de L6 y L7 entran en `main` en un solo PR, con sus README.
  - Entra si: el Inbox dice qué números de la cola faltan o hay que repetir.
  - Hecha si: lo repetido está en `main`.
  - Pasa a: Tomás.

**Análisis, informe y entrega:**

- [x] **A1. Análisis, gráficas y recomendación** (Fases 4 y 5). Lo hace Tomás. **Hecha el
  2026-12-11.**
  - Entra si: L6 está hecha.
  - Hecha si:
    - las tablas comparan A y B con run IDs y unidades;
    - la recomendación incluye sus límites y lo que la cambiaría;
    - está hecho el **análisis de escala del corpus** (`DECISIONS.md` #7, "Revisión del
      2026-12-08"), porque el corpus (1.220 libros) es pequeño frente a los ~70.000 de Gutenberg:
      - el tiempo de respuesta por franja de frecuencia (común, media, rara) en cada diseño, desde
        las filas de `k6-update-raw.csv.gz` de cada configuración, que llevan la franja en
        `extra_tags`. Enseña cómo crece el coste con la longitud de la lista de cada palabra;
      - la memoria y el disco por libro de cada diseño (muestreo por contenedor y tamaño del
        snapshot del A), y la extrapolación a 10.000 y 70.000 libros: dónde se queda sin memoria el
        A y qué crece en el B;
      - el informe dice el tamaño del corpus, por qué no es mayor y cómo se compara con los
        Stages 1 y 2;
    - la revisión de fin de la Fase 4 está hecha.
  - **Hecho (2026-12-11):** las tablas de escala A frente a B, con run IDs y unidades
    (`docs/analysis/scaling.md`, de `scripts/compare_designs.py`, #29): capacidad con garantía,
    búsquedas/s y p95 por nivel de clientes, dónde se para cada diseño, coste y frescura. Y sus
    cuatro gráficas (`docs/figures/scaling_*`, de `scripts/scaling_figures.py`): capacidad,
    latencia en C4, CPU a 200 clientes y frescura. Y la comparación de las caídas F1–F4
    (`docs/analysis/faults.md`, de `scripts/compare_faults.py`, con el resumen de §5.3 por diseño,
    y su gráfica `docs/figures/faults_timeline`, de `scripts/fault_figures.py`). Y el análisis de
    escala del corpus (`docs/analysis/corpus_scale.md`, de `scripts/corpus_scale.py`, y sus gráficas
    `docs/figures/corpus_*`, de `scripts/corpus_figures.py`): tiempo por franja de frecuencia,
    tamaño por libro y extrapolación a 10.000 y 70.000 libros. El tamaño de MongoDB se midió en el
    portátil con los 1.220 libros (`results/laptop-2026-12-11-b-size/`), porque el laboratorio no lo
    guardó. Y la recomendación (`docs/analysis/recommendation.md`, #30): el Diseño A, con sus
    límites, lo que la cambiaría y lo no concluyente. Y la revisión de fin de la Fase 4 (abajo,
    en la Fase 4), con su hueco 1 cerrado: la red por ordenador en la tabla de coste de
    `scaling.md` y la latencia del B por trozo (un trozo, el otro o los dos) frente al A.
    **Siguiente:** A2, el informe.
  - **Lo que dejó el ensayo para mirar** (sus README):
    - 15 tareas reintentadas durante la carga base sin caída (`a-load`, 13:22:19–20);
    - latencia máxima de ~1 s desde 100 clientes con p95 < 40 ms (`a-levels`);
    - respuestas viejas al cambiar de snapshot y 21 errores de la sonda (`a-f1-2`);
    - ~~el recuento de reintentos de la pasarela en `summary.md`~~: arreglado el 2026-12-09
      (contaba instancias y todo el log, y la tabla por ventanas contaba dos veces el segundo
      frontera). Los resúmenes del ensayo están rehechos: `a-f1-2` tiene 11 reintentos, todos
      contra `pc-1424`, la máquina caída.
  - **Lo que dejaron la S3 y la reserva para mirar** (sus README, en `results/lab-2026-12-1[01]-*`):
    - **El cuello de botella del B:** el `mongod` de `pc-1427` usa ~11,4 de sus 12 núcleos en todos
      los bloques de escala del B. Las búsquedas del shard alto tardan lo mismo que las del bajo:
      la carga no es solo la de sus postings (`b-c4`).
    - **`b-base`, 99 % de errores a 200 clientes:** la comprobación de "listo" de la única
      instancia tardó más de su plazo (800 ms) y la pasarela se quedó sin instancias. Causa
      probable, sin comprobar: el pool de 100 conexiones de MongoDB por defecto.
    - **La pasarela se vacía al cambiar el primario** en `b-f3` (6 s sin servicio al restaurar) y
      en `b-f4` (dos cortes de ~7 s, al perder la mayoría y al recuperarla). Correlación, sin
      causa comprobada; puede ser el mismo mecanismo de `b-base`.
    - **`b-f3`, 6 tareas `failed`:** agotaron sus 5 intentos mientras `boogle-rs1` no tenía
      primario (~2 min). Se recuperaron con `control -retry-failed`. Las búsquedas siguieron
      durante la caída gracias a `primaryPreferred`; el `RUNBOOK.md` (F3 del B) esperaba que
      fallaran las del shard alto: corregirlo al escribir el informe.
    - **`b-f4`, primera prueba de la nota "not checked yet" de `docs/design_b.md`:** sin mayoría
      en `boogle` ni en el config server, la búsqueda **no** siguió entera: 31 % de fallos con las
      máquinas caídas.
    - **`a-f3`, 4 búsquedas fallidas:** 2 por intentos contra máquinas muertas aún en la pasarela;
      2 porque las trabajadoras restauradas entraron en la pasarela 0,2 s después de arrancar, antes
      de cargar el snapshot (36 rechazos `index not loaded yet`). Causa probable, sin comprobar: el
      agente de Consul rearrancado recupera el último estado `passing` de su comprobación.
    - **`mongod` de `boogle-rs1` en `pc-1415` se cayó solo en las dos cargas base del B** (jueves,
      pánico de WiredTiger; viernes, violación de segmento). Docker lo rearrancó; las 2 y 3 tareas
      que fallaron se reintentaron bien. Son los reintentos de `b-load` que arrastra
      `retried_tasks` en todos los bloques siguientes.
    - ~~**Postings:** el snapshot del A cuenta 6.140.987 y el B 5.992.826 para los mismos 1.020
      libros (2,4 % más en el A)~~: explicado el 2026-12-11. Con 1.220 libros el B del portátil
      tiene exactamente las del A (7.285.222). El recuento del B sale de `$collStats`, que puede
      fallar tras la caída de `pc-1415`; las consultas dieron 29 de 29
      (`results/laptop-2026-12-11-b-size/README.md`).
    - **`a-c2`:** las repeticiones 2 y 3 están contaminadas por uso ajeno de `pc-1415`; la 1 es la
      medida limpia.
    - **Respuestas viejas al cambiar de snapshot** en el A (`a-c4`, `a-c3`, `a-f2`), como en el
      ensayo.
    - ~~**`runreport` no da el grupo de la pasarela** en F2–F4 ("not recorded" en `summary.md`)~~:
      arreglado el 2026-12-11. La pasarela solo apunta su grupo cuando cambia y el log recogido
      empieza con el bloque; si no hay línea antes de la caída, el grupo de antes son las
      instancias que respondieron por la pasarela en los 30 s previos (4 en todas). Resúmenes y
      `timeline.csv` de las 5 caídas regenerados.
- [ ] **A2. Informe PDF y `README.md`.** Lo escribe entero el Integrador (Tomás, con su Claude),
  viernes 11 y sábado 12, una vez los resultados de la S3 están en `main`; el equipo lo revisa
  antes de la entrega (decidido por Tomás el 2026-12-05: el informe va al final, sin borradores
  previos del equipo).
  - Entra si: A1 está hecha.
  - Hecha si:
    - la matriz de requisitos está en verde;
    - Aythami ha revisado el informe;
    - el informe enlaza el repo y el vídeo;
    - `README.md` tiene una sección de la estructura del repo que sigue el esquema del profesor
      (2026-12-04): servicios, su arquitectura hexagonal (modelo, puertos, dominio y
      adaptadores), pruebas, la distribución construida y la automatización (construir, pruebas de
      integración, entrega, despliegue y monitorización), cada bloque con sus carpetas;
    - `docs/architecture.md` describe los dos diseños, no solo la base común de la Fase 1
      (revisión de las Fases 2 y 3);
    - el informe junta las diferencias inevitables entre A y B (§4.1; `DECISIONS.md` #3 punto 10,
      #28 y las notas de `scaling.md` y `faults.md`) y dice que la velocidad del enlace de red no
      se apuntó (revisión de la Fase 4);
    - `RUNBOOK.md` corrige lo que se esperaba de F3, con lo que pasó en `a-f3` y `b-f3`;
    - la revisión de fin de la Fase 5 está hecha.
  - **Hecho (2026-12-11, Javier):** el informe completo, `docs/report/report.tex` (con
    `sections/`) y `docs/report/report.pdf`, 34 páginas, en inglés: las seis partes del §6.1 del
    enunciado, con portada (nombres e IDs), diagramas de los dos diseños, matrices nodo×tarea,
    trazas, método, resultados de `docs/analysis/` con run IDs, la elección (#30), las diferencias
    inevitables (con la velocidad del enlace no apuntada) y el mapa run ID → tabla o figura. Se
    compila con `latexmk -pdf report.tex` desde `docs/report/`.
  - **Hecho (2026-12-12, Javier):** `README.md` reescrito para los dos diseños (fila D1c de la
    matriz): resultados en resumen, la estructura del repo con el esquema del profesor (servicios,
    arquitectura hexagonal, pruebas, distribución construida y automatización, cada bloque con sus
    carpetas), prerrequisitos y versiones, el despliegue de cada diseño en el laboratorio, la
    configuración de las herramientas, cómo reproducir los experimentos y el informe.
  - **Hecho (2026-12-12, Javier):** `docs/architecture.md` describe los dos diseños, no solo la
    base común: despliegue físico, tabla de diferencias, diagramas y flujos de publicación (A) y de
    consulta (B), los paquetes de cada diseño en la arquitectura hexagonal (`indexpublisher`,
    `memindex`, el troceado en `internal/mongodb`, `discovery` y `consul`), cómo encajan en los
    mismos núcleos, almacenamiento por diseño, la migración desde el Stage 2 y las decisiones 9–11
    (#26, #25, #3). Los 11 diagramas mermaid pasan el analizador de mermaid 11.
  - **Hecho (2026-12-12, Javier):** `RUNBOOK.md` corrige lo esperado de F3 en el B (las búsquedas
    siguieron durante la caída por `primaryPreferred`; el corte llegó al restaurar; las 6 tareas
    `failed` necesitan `-retry-failed` antes de la comprobación final) y cuenta lo que pasó en
    `a-f3`. `docs/coordination.md` deja de decir que MongoDB es una sola instancia y enlaza las
    filas de fallos a las ejecuciones del laboratorio (`a-f1`, `fault-b`, `b-f3`, `b-f4`).
  - **Hecho (2026-12-12, Javier):** primera ronda de revisión del informe (35 páginas): enlaces
    internos y el índice en negro, el cuerpo en la misma fuente sin remates que los encabezados,
    "§" cambiado por "statement section", las hipótesis en dos guiones, el Diseño B llamado
    "sharded index" (partido por término y compartido por todas las instancias) y un apéndice C
    con las 31 entradas de `DECISIONS.md` y dónde se usa cada una. Y el logo del proyecto en la portada,
    que sigue cabiendo entera en la página 1.
  - **DNI fuera del repositorio (2026-12-12, decidido por Javier):** la historia de `main` desde
    `ac2f45e` se reescribió para quitar los DNI de `report.tex` y `report.pdf` (los hashes de esos
    commits cambiaron; todos deben volver a clonar o hacer `git reset --hard origin/main`). El
    `report.pdf` del repo los pone como *withheld*. La copia para el campus se compila en local:
    `latexmk -pdf -jobname=report-submission report.tex` desde `docs/report/`, con los DNI de
    `docs/report/students.tex`; los dos ficheros los ignora Git. Falta pedir a GitHub que borre
    los commits viejos de su caché antes de hacer público el repositorio.
  - **Segunda ronda de revisión (2026-12-12, Javier):** `scripts/compare_designs.py` añade la media y
    el máximo por nivel y la nota de tiempos agotados (ninguno: el más lento, 2,4 s; k6 espera 60 s)
    a `docs/analysis/scaling.md`, y el informe los recoge (tabla 16); nueva sección 4.4 sobre la
    replicación en el B, con `w: 1` y las lecturas de secundarios como no probados; F3 sin la
    contradicción con el método; F4 con sus cortes de 9 s y 7 s; los "4 fallos" con su intervalo en
    el informe, el README y el `RUNBOOK.md`; el límite de unos 50.000 libros explicado frente a los
    ~58.000 del cálculo; `rs0` llamado `boogle` en todo el informe; la exportación sin la cifra con
    carga, porque los logs de esos bloques solo están en la Release; los ficheros swagger del README
    con su nombre real. 36 páginas.
  - **Alerta de Dependabot (2026-12-12, Javier):** `github.com/klauspost/compress`, indirecta del
    driver de MongoDB, sube de v1.19.2 a v1.20.2 por un pánico del decodificador zstd con datos
    manipulados. Nuestro MongoDB no negocia zstd, así que no nos alcanzaba. `go mod tidy` quitó
    además `golang.org/x/sys`, que ningún fichero importa. `gofmt`, `go vet` y `go test` limpios.
  - **Auditoría final (2026-12-13, Javier):** todo el repositorio contra el enunciado, sin el vídeo.
    Ningún requisito sin cubrir. Comprobado: todas las ejecuciones que cita el informe existen; las
    sumas de `results/` (177 `SHA256SUMS`, 127 completas solo con Git y 50 a las que solo les faltan
    ficheros de las Releases, todos en su `large-files.txt`; ninguna suma distinta); `scaling.md` y
    `faults.md` se regeneran idénticos solo con Git; el informe compila limpio y sus 91 rutas
    existen; la especificación OpenAPI coincide con las rutas; los 78 `.md` sin enlaces rotos; `gofmt`
    limpio, ninguna función de más de 50 líneas, scripts y YAML/JSON válidos; ningún DNI. Arreglado
    en `docs/final-audit`:
    - `corpus_scale.md` solo sale igual con los logs de la Release `lab-2026-12-10` (con Git solo,
      el snapshot se queda en 1.020 libros): lo dicen el README ("Reproducing the experiments") y
      el apéndice A del informe;
    - la URL de las Releases en el README y en el informe;
    - `/raw/` y `*.mp4` en `.gitignore` (unos 540 MB de vídeo sin ignorar);
    - el enlace roto de `docs/mongodb.md`; la URL de la convención de nombres que faltaba en la
      copia del enunciado; `internal/indexstore/` fuera del árbol de `CLAUDE.md` (#3 ya decía que
      no hacía falta);
    - en la matriz de Aythami, D1b (177 sumas, no 108) y D2 (36 páginas; los DNI solo en la copia
      del campus), y el número de escenas de D2 y D3;
    - la tabla de escenas del informe con el epílogo del frontend (`web/`, grabado en un portátil,
      no es una ejecución del laboratorio) entre las escenas 7 y 8, también en
      `docs/video_script.md`.
  - **Vídeo enlazado (2026-12-13, Javier):** https://youtu.be/PJhArROMlWI, no listado, 5 min 34 s.
    Revisada la versión final: corregidos la URL del cartel final (`bigdata-devs`, con guion) y el
    subtítulo del relevo, que ya no parte la hora. El enlace va en la portada y la sección 4.9 del
    informe, con el minuto en que empieza cada escena medido en ese fichero (las escenas 1–7 no se
    movieron; el epílogo del frontend ocupa de 4:51 a 5:23 y el cartel final empieza en 5:23), en el
    README y en `docs/video_script.md`. Los dos PDF recompilados; la matriz, en 28 ✅.
  - **Falta en A2:** solo la revisión del informe por Aythami; con ella, A2 queda hecha.
  - Pasa a: Tomás (entrega).
- [ ] **A3. Entrega, domingo 13.** Tomás sube el PDF.
  - **Etiqueta de entrega (2026-12-13, Javier; `DECISIONS.md` #17, punto 4):** como en el Stage 2,
    `v1.0.0` sobre el commit de este registro y una Release "Stage 3: Distributed Search Cluster"
    con las notas de la entrega. `runreport` comprobado antes: regenera igual los resúmenes de
    `lab-2026-12-11-b-f2`.
  - Entra si: A2 está hecha, y el profesor puede abrir el repositorio: `stage_3` es privado y él
    no es colaborador (revisión del 2026-12-09). Hacerlo público o invitarle lo decide el equipo.
  - Hecha si: el PDF está en el campus virtual.
  - Pasa a: todos (defensa).

**En paralelo, desde ya:**

- [x] **P1. `docs/requirements_matrix.md`.** Lo hace Aythami. Hecha el 2026-12-06 (`5f9a4eb`,
  revisada en `2e3ec77` tras las observaciones del Integrador): 28 filas, 12 ✅, 13 🔶 y 3 ❌.
  Las 🔶 y ❌ ya tienen tarea (L1/L2, L6, A1, A2, P4).
  - Entra si: nada.
  - Hecha si: cada punto de `CLAUDE.md` §3.2 tiene su evidencia, o su hueco anotado en el Inbox.
    Tiene que estar en verde antes del sábado 12.
  - Pasa a: Tomás.
  - Sigue: Aythami la repasa tras L1/L2 (lunes 7) y tras L6 (jueves 10), y hace el barrido final
    el viernes 11, antes del informe (A2).
  - Repaso tras L1/L2 hecho el 2026-12-07 (`215d948`): 15 ✅, 10 🔶 y 3 ❌. A3c, A5 y A8c pasan a
    ✅; A7b sigue 🔶 hasta la caída del A con carga (L4); A1 sigue 🔶 hasta que un paquete
    registre los hilos. Su aviso para L3.6 se cumple: `lab-2026-12-09` incluye `31d007e`. Las dos
    observaciones del Integrador sobre A7b (2026-12-06) están corregidas en la matriz.
  - **Barrido final hecho el 2026-12-11 (`a9472c3`):** 25 ✅, 1 🔶 y 2 ❌. Aceptadas las cinco
    correcciones de Tomás del 2026-12-09; B2, B3, B4, B5, C2, C3, C4 y D1b pasan a ✅. Quedan D1c
    (`README.md`) y D2 (informe), de A2, y D3 (vídeo), de P4. **Aviso para Aythami (2026-12-12):** en
    B2, `b-f3` acertó 18 de 29 tal como quedó el bloque (11 distintas), no "11/29"
    (`results/lab-2026-12-11-b-f3/README.md`, `docs/analysis/faults.md`). D2 pasa a ✅ cuando el
    informe esté en `main` y ella lo haya revisado.
  - **Correcciones de Aythami del 2026-12-12 (`a582ee4`):** B2 corregida (18 de 29); D1c, D2 y D3 en
    🔶, así que la matriz queda en 25 ✅, 3 🔶 y 0 ❌, y las tres filas esperan el enlace del vídeo.
    Su aviso de que los DNI se publicarían con el repositorio está resuelto (A2, "DNI fuera del
    repositorio"). Tras la reescritura, el commit del README que cita D1c es `109a5e8`.
- [ ] **P2. Reproducir una ejecución desde `RUNBOOK.md`.** Lo hace Alejandro (cambiado por Tomás el
  2026-12-11: Aythami no llegó a hacerlo en el laboratorio); es el "Hecho cuando" de la Fase 4.
  El enunciado no lo pide (§6.2 pide que se pueda reproducir); es un control propio y opcional.
  - Entra si: tiene el repo y los libros (`mirror.tar.gz` del paquete `lab-2026-12-10`, por USB o
    Drive). Unas 1–1,5 h.
  - Hecha si: en su portátil, siguiendo "Rehearsing on one computer" de `RUNBOOK.md`, levanta un
    diseño, carga los libros y la comprobación da 29 de 29; su `results/` está en `main` antes de
    cerrar el informe (sábado 12). El informe dice que fue en un portátil, no en el laboratorio.
  - Pasa a: Tomás.
- [x] **P4. Guion del vídeo y vídeo subido.** Lo hacen Alejandro y Carlos. Hecha el 2026-12-13:
  https://youtu.be/PJhArROMlWI (no listado, 5 min 34 s).
  - Borrador del guion: `docs/video_script.md` (Integrador, 2026-12-08). Alejandro y Carlos lo
    revisan antes del jueves 10. Decidido por Tomás: subtítulos en inglés puestos al editar, sin
    voz en el aula; grabador de pantalla de Fedora y un móvil, probados en el ensayo (L4) (#28,
    "el guion del vídeo").
  - Entra si: E1 está hecha (el guion) y L6 está hecha (subirlo).
  - Hecha si:
    - el guion dice qué ejecución muestra cada escena, antes del jueves 10;
    - el vídeo está en YouTube, no listado y con el título de `CLAUDE.md` §3.2, y su enlace lo
      tiene Tomás.
  - Pasa a: Tomás.
- [ ] **P5. Defensa (Fase 6).** La preparan todos, después de A3.

1. **Cerrar el Diseño A** (antes de la S1, ahora el lunes 7):
   - PR (d), replica set de MongoDB (#26, "Implementación, paso 1"): comprobado en el portátil el
     2026-12-02, también parando el primario a mitad de una carga, y fusionado;
   - PR (f), escrito (#25, "Implementación, paso 5"):
     - `deploy/design-a/`, elegido con `DESIGN=a` en el fichero de máquinas;
     - `docs/design_a.md`;
     - `scripts/node_task_matrix.sh`;
     - la sección de la S1 en el `RUNBOOK.md` (con la limpieza inicial y la clave SSH), su fichero
       de máquinas y `corpus/expected/smoke+base+update.json`;
   - ensayo completo del Diseño A en el portátil (2026-12-02, #25 "paso 5", punto 4): despliegue,
     matriz, traza de descubrimiento y caída de una trabajadora con datos, todo bien. Corrige dos
     fallos de la traza y la clave SSH de la S1 se copia a mano (`entrar` no tiene contraseña).

     La etiqueta `lab-2026-12-03` (`93f3915`) se creó para la S1 del jueves, que no se hizo. La S1
     del lunes 7 iba a desplegar `lab-2026-12-07` (`a94601c`), pero desplegó el paquete de
     `lab-2026-12-03`: solo difieren en textos, y sus tres ejecuciones lo dicen en su README.

     Las ejecuciones de la S1 son `lab-2026-12-07-design-a`, `-discovery-a` y `-fault-a`
     (`RUNBOOK.md`, "Third lab session").
2. **Diseño B** (Fase 3), con MongoDB troceado (#3), del jueves 3 al domingo 6, por Tomás. Su
   arquitectura está decidida (2026-12-03, #3 "Arquitectura"). Los pasos 1 (el despliegue del
   clúster troceado) y 2 (cada `postings_v<n>` troceada en `lentement`) están hechos y ensayados en
   el portátil (2026-12-03). Del paso 3, la S2 está preparada y ensayada en el portátil
   (2026-12-04, PR (a): `lab-b.hosts` y su sección en `RUNBOOK.md`), y `docs/design_b.md` escrito
   (PR (b)). La S2 pasa al lunes 7, justo después de la S1, con la etiqueta `lab-2026-12-07-2`
   (decidido el 2026-12-04: las dos caben en las 6 h de la mañana).
   Se intenta dejar hecho el máximo durante el fin de semana.
3. **Lista para Javier: hecha (2026-12-04).** Está en `RUNBOOK.md`, "Third lab session": "Before
   leaving home" (puntos 4 y 5), el paso 6 (los relojes, para el B), "After the session" e "If
   something fails". Tomás se la pasa el domingo 6 y el Claude de Javier la lee de ahí. El lunes,
   tras la S1, va la S2 (B).
4. **E1, el diseño del experimento, E2, sus herramientas, E3, el sexto ordenador, y E4, la S3 en
   `RUNBOOK.md` ensayada en el portátil con los dos diseños: hechos (2026-12-04 y 05, #28, #22).**
   L1 y L2 hechas el lunes 7 (S1 y S2); L3 hecha el martes 8 (etiqueta `lab-2026-12-09` y su
   paquete). L4, el ensayo, y L5, sus arreglos con la etiqueta `lab-2026-12-10` y su paquete en el
   USB, hechas el miércoles 9. La S3 (L6) se hizo el jueves 10 y la reserva (L7) el viernes 11:
   los 18 bloques están en `results/lab-2026-12-1[01]-*`, con sus README, y sus logs grandes en la
   Release `lab-2026-12-10` (#28, "Logs grandes"). **Lo siguiente es A1, el análisis** (con la
   lista de lo que dejaron la S3 y la reserva para mirar), **y A2, el informe.**

**Integrador en este momento:** Javier, desde el 2026-12-11 (relevo de Tomás tras A1; protocolo
comprobado sin discrepancias en `8cfc11d`). Antes, Tomás, del 2026-12-03 al 2026-12-11.
**Última actualización:** 2026-12-13.
**Último commit (asunto):** `docs: record the v1.0.0 submission tag`

---

## Resumen de una línea

Fase 0 (decidir y preparar) en curso: falta la matriz de requisitos de Auditoría (el Diseño B ya
está decidido: MongoDB troceado, `DECISIONS.md` #3). **Fase 1 cerrada el 2026-11-18:** la base
común funciona en 5 ordenadores del laboratorio (1 infra y 4 trabajadores), con 32 libros que pasan
de unas máquinas a otras y un trabajador que cambia de oficio solo con configuración. **Fases 2
(Diseño A, #25 y #26) y 3 (Diseño B, #3) cerradas el 2026-12-07,** tras su revisión de fin de fase:
los dos diseños funcionan en 5 ordenadores del laboratorio, con matriz nodo×tarea, traza de
descubrimiento y una caída de prueba cada uno (S1 y S2). Siguiente: los experimentos (Fase 4).

---

## Protocolo de relevo entre cuentas (todas usan plan Pro, no Max)

El Integrador se turna entre Tomás y Javier, cada uno en su ordenador y con su cuenta Pro, **nunca
a la vez**. La cuenta que retoma no ha visto nada de las conversaciones anteriores: este fichero,
`DECISIONS.md` y `git log` son lo único que tiene. Por eso:

Cada subtarea se hace en su propia rama y entra en `main` por un PR fusionado con "Rebase and
merge", nunca con squash (`CLAUDE.md` §6, `DECISIONS.md` #15). Así, este fichero en `main` describe
siempre la última subtarea terminada, y una subtarea a medias vive solo en su rama.

1. **Antes de escribir nada**, la cuenta que retoma ejecuta, en `stage_3/`:
   ```bash
   git switch main
   git pull
   git status
   git log -3 --format="%h %ad %an %s" --date=short
   git log -1 --name-only --format=""
   git branch -r --no-merged origin/main
   ```
2. **Comprobación en `main`:** el asunto del último commit debe ser exactamente el de "Último
   commit (asunto)" de arriba, **y** la lista de ficheros de ese último commit debe incluir
   `PLAN.md`, y `git status` debe estar limpio. (Si después del commit de la subtarea hay commits
   de Laboratorio o Auditoría que solo añaden `results/`, el inventario, la matriz o el Inbox,
   comprobar el último commit que no sea de ellos.)
3. **Ramas sin fusionar:** si el último comando lista una rama de subtarea, ahí hay trabajo a
   medias o pendiente de fusionar. Cambiar a ella (`git switch <rama>`), leer su `PLAN.md` (su
   "Tarea inmediata" dice hasta dónde llegó) y repetir la comprobación 2 en esa rama. Si su
   último commit es `wip: ...`, se continúa desde ahí; si es el cierre de la subtarea, falta abrir
   o fusionar su PR.
4. **Si todo cuadra:** actualizar "Integrador en este momento", leer `CLAUDE.md` y `CONTEXT.md`, y
   continuar exactamente desde "Tarea inmediata".
5. **Si algo no cuadra** (el último commit no incluye `PLAN.md`, el asunto no coincide, hay cambios
   sin commitear o sin subir en el otro ordenador, o hay más de una rama de subtarea abierta):
   **parar, no asumir nada**, anotarlo en el Inbox con la salida de los comandos, y preguntar a la
   persona saliente qué quedó a medias. Resolver la discrepancia es la nueva "Tarea inmediata"
   hasta que este fichero vuelva a reflejar el repo.
6. **Cada subtarea se cierra con un commit en su rama que incluye la actualización de este
   fichero**, con "Último commit (asunto)" igual al asunto de ese commit. Se sube la rama, se abre
   el PR y, verificada la subtarea, se fusiona con "Rebase and merge" y se borra la rama. Lo
   commiteado pero no subido no existe para el otro ordenador.
7. Si se ve venir el fin del cupo, la cuenta saliente cierra la subtarea en curso (commit, push y
   PR); si no le da tiempo, commitea lo que tenga en la rama con asunto `wip: ...`, la sube, y
   escribe en "Tarea inmediata" **de la rama** exactamente hasta dónde llegó y qué ficheros
   quedaron a medias. Nunca un `wip:` en `main`.

---

## Fases

### Fase 0 — Decidir y preparar
Estado: 🔲 en curso. Lo que queda de esta fase **no bloquea** empezar la Fase 1 en los portátiles
(el código común no depende del laboratorio ni del Diseño B).

- [x] Repo `bigdata-devs/stage_3` clonado en `Proyecto/stage_3` (sin carpeta anidada).
- [x] Plan de Claude: todas las cuentas son Pro (`DECISIONS.md` #2).
- [x] Commit inicial con `CLAUDE.md`, `CONTEXT.md`, `PLAN.md`, `DECISIONS.md`.
- [x] Integrador: Tomás, con Javier como relevo (`DECISIONS.md` #1).
- [x] Decidido cómo traer el código del Stage 2 (`DECISIONS.md` #4).
- [x] Decidido copiar el enunciado al repo (`DECISIONS.md` #5).
- [x] Decidido el uso del hardware: laboratorio para lo oficial, portátiles para desarrollar
      (`DECISIONS.md` #6).
- [x] Enunciado copiado en `docs/assignment/` (`.md` + `.pdf`).
- [x] Código del Stage 2 importado (`c15b3bf`, 158 ficheros, sin evidencia del Stage 2). Verificado
      el 2026-11-13: `gofmt` limpio, `go vet`, `go build` y `go test ./...` pasan con Go 1.27; los
      tests que necesitan MongoDB se saltaron porque no había servidor.
- [x] Roles por sorteo: Laboratorio Alejandro y Carlos, Auditoría Aythami (`DECISIONS.md` #1).
- [x] Sistema operativo del laboratorio: se arranca en Linux (`DECISIONS.md` #6).
- [x] **Primer miércoles de laboratorio** (2026-11-18), arrancando en Linux: si Docker está
      instalado y se puede usar sin pedir permisos especiales, si las máquinas se ven entre sí y
      desde un portátil por red (lo necesitan la copia de los libros, #8, y el paquete de
      imágenes, #11), qué puertos están abiertos, y CPU/RAM de cada una. Ya se sabe que las
      máquinas tienen internet por cable de red (visto por Tomás); falta saber si el portátil, por
      wifi, las ve. Resultado en `docs/cluster/inventory.md`. Adelantado el 2026-11-17 en otro
      laboratorio: Docker sin `sudo` sí, y una máquina llega al portátil por eduroam (puerto 8090).
      **Hecho el 2026-11-18:**
      - las 5 máquinas tienen Fedora 44 y Docker sin `sudo`;
      - se ven entre sí y llegan al portátil por eduroam, pero el portátil no llega a ellas;
      - una máquina conservó el disco al reiniciar (`DECISIONS.md` #9);
      - todo está apuntado en `docs/cluster/inventory.md`.
- [ ] Probar la conectividad entre portátiles fuera del laboratorio (eduroam suele bloquear el
      tráfico entre dispositivos; alternativa: router propio).
- [ ] Auditoría crea `docs/requirements_matrix.md` a partir de `CLAUDE.md` §3.2 (una fila por
      requisito, con columnas evidencia / estado).
- [x] Corpus decidido, con tamaños provisionales: humo 20 + base ~1.000 + actualización ~200,
      lista fija con checksums (`DECISIONS.md` #7).
- [x] Fuente de descarga decidida: copia local en el portátil generador de carga para la
      comparación A vs B, y ejecuciones aparte etiquetadas "fuente real" contra el mirror oficial
      gutenberg.pglaf.org (`DECISIONS.md` #8).
- [x] Registrado que el laboratorio se borra al reiniciar, con sus consecuencias (`DECISIONS.md`
      #9). En la comprobación del primer miércoles, mirar también si Docker sigue instalado tras
      reiniciar.
- [x] Tecnología del Diseño B (2026-12-02, `DECISIONS.md` #3): MongoDB troceado.
- [x] Fecha de entrega: domingo 2026-12-13; calendario en "Tarea inmediata".
- [ ] Revisión de fin de fase contra el enunciado (`CLAUDE.md` §5.5): secciones del enunciado
      y de `CLAUDE.md` §3.2 que toca la fase, la evidencia de cada una, y cada hueco convertido en
      tarea. Se marca la última, con fecha y resultado, y se presenta a Tomás antes de cerrar la fase.

**Hecho cuando:** enunciado y código del Stage 2 en el repo y verificados (hecho), roles
repartidos (hecho), corpus decidido (hecho, tamaños congelados en la Fase 1), máquinas del laboratorio
comprobadas, `docs/requirements_matrix.md` creado, y Diseño B decidido y registrado.

### Fase 1 — Base común (necesaria para los dos diseños)
Estado: ✅ hecha (2026-11-18). Detalle de las 17 casillas y de la revisión de fin de fase en
`docs/plan_archive.md`. Evidencia del "Hecho cuando": `results/lab-2026-11-18-phase1/`. Los huecos
de la revisión están como tareas en la Fase 2 (las primeras casillas), en la Fase 4 y en Preguntas
abiertas.

### Fase 2 — Diseño A: copias locales completas
Estado: ✅ hecha (2026-12-07, revisión de fin de fase abajo). Evidencia del "Hecho cuando":
`results/lab-2026-12-07-design-a/` y `-discovery-a/`.

- [x] Huecos de la revisión de la Fase 1, comprobados en el laboratorio el 2026-12-02
      (`results/lab-2026-12-02-smoke/`): 58 líneas de la pasarela para 58 búsquedas,
      `collect.sh` en las cinco máquinas, y 29 de 29 respuestas por la pasarela:
  - [x] Líneas de acceso de la pasarela (2026-11-18):
        - en el laboratorio están las 8 búsquedas de las 13:42, pero faltan las 18 de las
          13:16-13:20, que fueron anteriores a las recargas de las 13:32;
        - la causa más probable es el log con búfer (`buffer=64k flush=1s`); en el portátil no se
          reproduce;
        - ahora el log no tiene búfer (`deploy/gateway/nginx.conf`); probado en docker-compose con
          una recarga justo después de 5 búsquedas, y las 5 líneas están;
        - entra en el paquete de la próxima sesión.
  - [x] Script para sacar los resultados del laboratorio (2026-11-18, `DECISIONS.md` #24):
        - `scripts/collect.sh send`, en cada máquina, reúne sus logs, su estado, lo que otros
          scripts dejaron en su `results/<run_id>/` y, en la infra, las salidas del control; lo
          sube al servidor del paquete del portátil;
        - `scripts/collect.sh accept`, en el portátil, comprueba las sumas y lo pasa a
          `results/<run_id>/`, sin pisar nunca una ejecución;
        - `node.sh control` guarda su salida en un fichero;
        - probado sin Docker y ensayado en Windows con Docker Desktop (`DECISIONS.md` #24); se
          usa en la próxima sesión (`RUNBOOK.md`, sección 7).
  - [x] `scripts/bundle.sh build` en el portátil de Javier (2026-11-18, `DECISIONS.md` #21): la
        copia local de `hashicorp/consul:2.0.4` estaba incompleta. Se arregló borrándola, y el
        error y su arreglo quedan en `RUNBOOK.md` ("The lab bundle").
  - [x] Resultados esperados (2026-11-18, `DECISIONS.md` #23):
        - 29 consultas fijas en `corpus/queries.txt`;
        - `corpus expect` calcula sus respuestas desde el espejo, sin el clúster
          (`corpus/expected/smoke.json` y `base.json`);
        - `control -check-queries` las compara con la pasarela;
        - probado en el ensayo de un solo ordenador: 29 de 29 con el montón humo;
        - se ejecuta en la próxima sesión de laboratorio (`RUNBOOK.md`, paso 7).
- [x] Diseño del Diseño A (2026-11-25, `DECISIONS.md` #25): versión completa (índice y catálogo)
      publicada en Garage por una tarea `publish`, cada instancia de búsqueda la descarga y la
      sirve desde memoria, readiness con un retraso máximo T, y publicación tras X segundos sin
      indexar o como mucho cada T_max.
- [x] Primer paso (2026-11-29, `DECISIONS.md` #25, "Implementación, paso 1"):
      - `internal/memindex`: la foto, su fichero gob+gzip con número de formato, y la búsqueda y
        el catálogo desde memoria, con las mismas respuestas que MongoDB;
      - `worker -export-snapshot` exporta la versión publicada a un fichero;
      - `worker -index-snapshot` sirve la búsqueda desde ese fichero, sin MongoDB;
      - medidas orientativas con los libros reales: la base ocupa 24 MB en fichero y 110 MB en
        memoria;
      - T, X y T_max provisionales.
- [x] Primer paso comprobado en el portátil de Javier (2026-11-29, `DECISIONS.md` #25): tests con
      MongoDB real, equivalencia de 29 de 29 con los montones humo y base, y tiempo de
      exportación. T, X y T_max quedan fijados.
- [x] Readiness con Garage caído (2026-11-29, `DECISIONS.md` #25): no se castigan los fallos
      compartidos, y el puntero solo cambia tras subir la versión y comprobar que se lee.
- [x] Velocidad de la exportación (2026-12-02, `DECISIONS.md` #25): no se acelera. En el
      laboratorio, 21,4 s para 1020 libros y la versión publicada ~34 s después del último libro;
      se reporta como coste del Diseño A.
- [x] Publicación a mano, PR (a) (2026-11-29, `DECISIONS.md` #25, "Implementación, paso 2"):
      - tareas `publish:<n>`;
      - `internal/indexpublisher`: exportar, subir a Garage, volver a leer y mover el puntero
        `index_snapshots` de forma condicional;
      - `control -publish`.

      Comprobada en el portátil el 2026-11-29: tests contra MongoDB y Garage, dos publicaciones
      y la misma SHA-256 que la exportación directa (#25).
- [x] Publicación automática, PR (b) (2026-11-30, `DECISIONS.md` #25, "Implementación, paso 3"):
      - cada trabajador de indexación con `-publish-quiet` mira cada 2 s las tareas `index`
        terminadas después de la última exportación y apunta `publish:<n>` tras X sin cambios o
        T_max desde el primero, sin líder;
      - una publicación fallida se vuelve a ofrecer pasado T_max;
      - apagada por defecto; se enciende con `PUBLISH_QUIET` en los compose y en el fichero de
        máquinas.

      Comprobada en el portátil el 2026-11-30: tests contra MongoDB, y publicación sola unos
      10 s después de la última tarea `index`, sin publicaciones de más (#25).
- [x] Cada instancia de Search sigue las versiones, PR (c) (2026-12-01, `DECISIONS.md` #25,
      "Implementación, paso 4"):
      - con `-search-index snapshots` descarga cada versión nueva directamente a memoria, comprueba
        su suma y la cambia de golpe;
      - sirve `/search`, `/books/{id}` y `/search/filters` desde memoria, con `X-Index-Version`, y
        la pasarela registra esa versión en su log;
      - su readiness sigue la regla de #25.

      Comprobada en el portátil el 2026-12-01: 29 de 29 respuestas desde la versión publicada, la
      versión 2 llega sola, y sigue lista y respondiendo con MongoDB caído (#25). No entra en el
      paquete del miércoles.
- [x] Replicación de la lista de tareas y el datamart (MongoDB replica set), compartida con el
      Diseño B (`DECISIONS.md` #26): tres máquinas de datos (`pc-1427`, `pc-1424`, `pc-1423`), y
      Garage, la pasarela y Consul en `pc-1427` como dependencias declaradas (Garage sin replicar,
      recorte del 2026-12-02). Comprobada en el portátil el 2026-12-02, también con el primario
      caído a mitad de una carga. Falta desplegarla en el laboratorio (S1).
- [x] `deploy/design-a/` (2026-12-02, #25 "paso 5"): el Diseño A se elige con `DESIGN=a`; en el
      laboratorio, 4 instancias de cada servicio en 4 máquinas. Falta desplegarlo allí (S1).
- [x] Documentar el Diseño A (2026-12-02, `docs/design_a.md`): colocación y durabilidad de
      documentos e índice, réplicas, regla de visibilidad con las medidas del laboratorio,
      readiness, dependencias y límite de fallos.
- [x] Matriz nodo×tarea con evidencia (task ID + nodo) de ingestion, indexing y search para cada
      worker. Hecha en el laboratorio el 2026-12-07 (`results/lab-2026-12-07-design-a/`): las
      cuatro trabajadoras ingirieron, indexaron y sirvieron búsquedas, y 777 libros se indexaron en
      otra máquina. Con la base común ya está (`results/lab-2026-12-02-base/README.md`): las cuatro
      trabajadoras ingirieron, indexaron y respondieron búsquedas, y dos hicieron una publicación.
      El script `scripts/node_task_matrix.sh` ya la saca de los logs. Falta repetirla con el Diseño A
      completo (S1, `lab-2026-12-07-design-a`) y con el B.
- [x] Trazas de una instancia entrando, otra saliendo del pool y otra recuperada volviendo a servir,
      con estados de salud, miembros del pool, IDs de petición y tiempo de propagación. Hechas en el
      laboratorio el 2026-12-07 (`results/lab-2026-12-07-discovery-a/`): 144 peticiones, ninguna
      fallida.
      `scripts/trace_discovery.sh` ensayado con el Diseño A en el portátil (2026-12-02, dos fallos
      corregidos, #25 "paso 5"). Falta en el laboratorio (S1, `lab-2026-12-07-discovery-a`).
- [ ] Revisión de fin de fase contra el enunciado (`CLAUDE.md` §5.5): secciones del enunciado
      y de `CLAUDE.md` §3.2 que toca la fase, la evidencia de cada una, y cada hueco convertido en
      tarea. Se marca la última, con fecha y resultado, y se presenta a Tomás antes de cerrar la fase.
  - [x] **Hecha el 2026-12-07, junto con la de la Fase 3, y presentada a Tomás, que aprobó cerrar
    las dos fases.** Secciones revisadas: §2.1, §2.2, §2.3, §3, §3.1 y §3.3, y `CLAUDE.md` §3.2
    "Architecture and coordination". Evidencia del A:
    - instancias en máquinas distintas, y réplicas de servicio frente a réplicas de datos: README de
      `lab-2026-12-07-design-a`, "Topology";
    - reparto del trabajo y reintentos: `docs/coordination.md` y #16;
    - 29 de 29 con 20 y con 1020 libros;
    - matriz nodo×tarea completa;
    - cambio de papel por configuración: `lab-2026-11-18-phase1`;
    - colocación, visibilidad y dependencias: `docs/design_a.md`;
    - readiness según el snapshot cargado y traza completa: `discovery-a`.

    Huecos y adónde van:
    - los hilos por trabajadora (§2.1) salen con `lab-2026-12-09` (PR #62), en L4;
    - retomar tareas tras una caída en el A (§2.3), en L4 (`fault-a` con carga);
    - `docs/architecture.md` describe solo la Fase 1, en A2;
    - la comparación del coste de las copias con la latencia local (§3.1) es de la Fase 4 (#28).

**Hecho cuando:** todo lo anterior funciona en el clúster del laboratorio y su evidencia está
guardada.

### Fase 3 — Diseño B: índice repartido
Estado: ✅ hecha (2026-12-07, revisión de fin de fase abajo). Evidencia del "Hecho cuando":
`results/lab-2026-12-07-design-b/`, `-discovery-b/` y `-fault-b/`.

- [x] Arquitectura del Diseño B (2026-12-03, `DECISIONS.md` #3 "Arquitectura"), aprobada por Tomás
      antes de escribir código:
      - 2 trozos de 3 copias: `rs0` es el replica set de #26 y `rs1` va en `pc-1415`, `pc-1416` y
        `pc-1427`;
      - clave `{term: 1}` por rangos, partida en un término fijo y con el balanceador apagado;
      - servidores de configuración en las tres máquinas de datos y un `mongos` en cada máquina;
      - readiness que toca los dos trozos;
      - límite de hasta 2 máquinas (en el A, 3).
- [x] Paso 1, despliegue (2026-12-03, #3 "Implementación, paso 1"):
      - `deploy/design-b/` y `DESIGN=b`, con la marca `rs1`, los servidores de configuración, un
        `mongos` por máquina y el tope de caché de cada `mongod`;
      - `node.sh data`, `init` y `status` para el clúster troceado, y `net_check.sh` con los puertos
        nuevos. El Diseño A no cambia.

      Ensayado en el portátil: el clúster arranca, el montón humo da 29 de 29 por `mongos`, y aguanta
      la caída del primario de cada trozo. Falta comprobar, en la S2, de qué reloj sale `$$NOW` a
      través de `mongos` (la documentación no lo dice): comparar la hora de las cinco máquinas antes
      de medir.
- [x] Paso 2, reparto del índice (2026-12-03, #3 "Implementación, paso 2"):
      - `corpus split-term` calcula el término de corte desde el espejo: `lentement`, fijado en
        `deploy/design-b/design.env`;
      - zonas `postings-lower` (`boogle`) y `postings-upper` (`boogle-rs1`) en `init`, y cada
        `postings_v<n>` troceada al crearla;
      - lecturas `primaryPreferred` en el B. La readiness ya tocaba los dos trozos. Sin paquete
        nuevo ni cambios en el Diseño A.

      Ensayado en el portátil: 29 de 29 con el índice partido; sin mayoría en `boogle-rs1` la
      búsqueda sigue y la indexación de esa mitad espera; con `boogle-rs1` entero parado, la
      pasarela responde 503 y todo vuelve a estar listo 14 s después de arrancarlo.
- [x] Paso 3, PR (a), la S2 preparada (2026-12-04, #3 "Implementación, paso 3, PR (a)"):
      - `deploy/cluster/lab-b.hosts`, y el paquete lleva todos los ficheros `lab*.hosts`;
      - `node.sh status` enseña dónde vive cada trozo del índice y la hora de cada máquina;
      - la sección de la S2 en `RUNBOOK.md`: `lab-2026-12-07-design-b`, `-discovery-b` y `-fault-b`
        (prevista el 9, movida al lunes 7 tras la S1).

      Ensayada entera en el portátil: 29 de 29 con humo y base, matriz, traza sin fallos, y la caída
      del primario de `boogle-rs1` a mitad de carga acaba con `indexed=200 failed=0`.
- [x] Corrección (2026-12-04, #3 "Corrección"): los servidores de configuración guardan sus datos
      en su volumen (`--dbpath`); antes los perdían al recrear el contenedor. Arranque en frío del
      clúster B entero en `RUNBOOK.md` §4.
- [x] Paso 3, PR (b) (2026-12-04, #3 "Implementación, paso 3, PR (b)"): `docs/design_b.md`, con lo
      comprobado en el ensayo. Toda búsqueda con resultados se mezcla en `boogle` (`pc-1427`).
      Quedan para el laboratorio la frescura, la búsqueda sin mayoría en los servidores de
      configuración y los relojes.
- [x] Corrección (2026-12-04, #3 "Corrección: el índice de la clave de reparto"): cada
      `postings_v<n>` reutiliza su índice único como índice de la clave; sin el `{term: 1}` de
      más (~210 MB por trozo).
- [x] Corrección (2026-12-04, #3 "Corrección: las pruebas usan su propia base"): las pruebas de
      MongoDB ya no pueden borrar una base que no acabe en `_test`.
- [x] Matriz nodo×tarea y trazas de descubrimiento del Diseño B en el laboratorio. Hechas en la S2,
      el 2026-12-07: matriz completa con 763 libros indexados en otra máquina
      (`lab-2026-12-07-design-b`) y traza sin ninguna de las 125 peticiones fallida
      (`lab-2026-12-07-discovery-b`).
- [ ] Revisión de fin de fase contra el enunciado (`CLAUDE.md` §5.5): secciones del enunciado
      y de `CLAUDE.md` §3.2 que toca la fase, la evidencia de cada una, y cada hueco convertido en
      tarea. Se marca la última, con fecha y resultado, y se presenta a Tomás antes de cerrar la fase.
  - [x] **Hecha el 2026-12-07, junto con la de la Fase 2, y presentada a Tomás, que aprobó cerrar
    las dos fases.** Mismas secciones, más §3.2. Evidencia del B:
    - 4 instancias de cada servicio en 4 máquinas, y el índice partido al 50/50 en dos trozos de 3
      copias: README de `lab-2026-12-07-design-b`;
    - 29 de 29 con cada mitad del índice en otras máquinas;
    - matriz nodo×tarea completa;
    - dónde vive cada trozo y cómo llega una consulta a sus datos: `docs/design_b.md` y
      `node.sh status`;
    - tareas retomadas tras la caída de una máquina en el laboratorio (`fault-b`);
    - traza completa (`discovery-b`).

    Huecos y adónde van:
    - los hilos por trabajadora (§2.1), en L4, como en el A;
    - el reequilibrado (§3.2): el B no reequilibra (balanceador apagado, corte fijo). Va a la Fase 4
      como decisión de antes de la S3: medirlo o justificarlo en el informe;
    - los efectos del acceso remoto y de la replicación (§3.2) se miden en la Fase 4 (#28);
    - la prueba de límite opcional, sin mayoría en los servidores de configuración, sigue en #28.

**Hecho cuando:** igual que Fase 2, con el Diseño B.

### Fase 4 — Experimentos
Estado: 🟡 experimentos hechos (S3, 2026-12-10, y reserva, 2026-12-11) y revisión hecha el
2026-12-11; se cierra cuando entre P2 (Alejandro).

- [x] Preparar el sexto ordenador (`DECISIONS.md` #22): proponer cómo le llegan los libros cada
      sesión (por ejemplo, el archivo del corpus dentro del paquete) y cómo los sirve sin Go, y un
      tipo de máquina propio en el fichero de clúster. El inventario apunta además la velocidad de
      su enlace de red. Hecho en E3 (`pc-1426`, #22); la velocidad del enlace no se apuntó (va al
      informe, A2).
- [x] Antes de medir: escribir la carga de trabajo y la pregunta que responde la comparación
      (2026-12-04, `DECISIONS.md` #28).
- [x] Reequilibrado del Diseño B (§3.2, de la revisión de las Fases 2 y 3): decidido el
      2026-12-08, no se mide y se justifica en el informe (balanceador apagado y corte fijo,
      `DECISIONS.md` #3, punto 2).
- [x] Comprobar que los dos diseños devuelven los mismos resultados para el mismo estado lógico del
      índice antes de comparar velocidad: `control -check-queries` con el fichero del montón cargado
      (`DECISIONS.md` #23). 29 de 29 con 1.020 libros en `lab-2026-12-10-a-load` y
      `lab-2026-12-11-b-load`.
- [x] Benchmarks pareados con la disciplina del Stage 2 (herencia H12) corrigiendo sus debilidades
      (H13): baseline + ≥3 configuraciones de escalado, ≥3 repeticiones, k6 en su propio nodo;
      métricas de `CLAUDE.md` §3.2 (ingestion, indexing, search, index freshness, recursos por
      nodo, recuperación).
- ~~Ejecuciones de ingesta "fuente real" contra gutenberg.pglaf.org, y el `-timeout` de la ingesta
  que necesitaban~~: quitadas el 2026-12-08 porque el enunciado no las pide (`DECISIONS.md` #8,
  "Cambio").
- [x] Pruebas de caos en cada diseño, escribiendo antes línea base sana, comportamiento esperado,
      límite declarado y procedimiento de restauración: 1 nodo (obligatorio); 2–3 nodos
      concurrentes (si la topología lo permite; si no, justificar); restaurar y repetir. Lo que
      supere el límite declarado se etiqueta como *limit test*. Cada caída registra su tipo:
      parada del proceso, desconexión de red o reinicio (nodo vacío, `DECISIONS.md` #9).
- [x] Disponibilidad e integridad medidas y reportadas **por separado** (IDs de documento,
      checksums, versiones de índice; trabajo perdido, duplicado u obsoleto).
- [x] Cada ejecución en `results/<run_id>/` con config, logs, salida de k6, CPU/RAM/red por nodo y
      hora exacta y tipo de cada caída provocada, copiada fuera del laboratorio al terminar
      (`scripts/collect.sh`, `DECISIONS.md` #24).
- [x] Revisión de fin de fase contra el enunciado (`CLAUDE.md` §5.5): secciones del enunciado
      y de `CLAUDE.md` §3.2 que toca la fase, la evidencia de cada una, y cada hueco convertido en
      tarea. Se marca la última, con fecha y resultado, y se presenta a Tomás antes de cerrar la fase.
      **Hecha el 2026-12-11** y presentada a Tomás en el chat. Revisados el §4 (4.1–4.3) y el §5
      (5.1–5.3) del enunciado y los puntos "Experiments" y "Fault tolerance" de `CLAUDE.md` §3.2:
      - **Con evidencia:** pregunta y carga (#28); equivalencia de consultas (arriba); base y
        C2–C4 con 3 repeticiones, ordenadores e instancias por separado (`docs/analysis/scaling.md`);
        ingesta, indexación, búsqueda, frescura, CPU y memoria (`scaling.md`); decisión
        (`docs/analysis/recommendation.md`, #30); F1–F3 en los dos diseños y F4 en el B, con
        *limit tests* marcados, parada de procesos (`docs/analysis/faults.md`); disponibilidad,
        reintentos, respuestas viejas, preparación, grupo de la pasarela, relevo y vuelta
        (`faults.md`, `docs/figures/faults_timeline`, los README); integridad y resumen por diseño
        de §5.3 (`faults.md`).
      - **Huecos y adónde van:**
        1. La red por nodo (§4.2) solo está en `resources.csv`, y el efecto del acceso remoto del
           B (§3.2, un trozo frente a los dos) solo en cada `summary.md` → A1, una tabla más.
           Hecho el 2026-12-11 (`docs/analysis/scaling.md`).
        2. Las diferencias inevitables (§4.1) están repartidas en #3, #28 y las notas de las
           tablas, y la velocidad del enlace de red no se apuntó → A2, en el informe.
        3. Lo esperado de F3 en `RUNBOOK.md` no coincide con lo que pasó → A2.
        4. Nadie fuera del Integrador ha reproducido una ejecución desde `RUNBOOK.md` (el "Hecho
           cuando") → P2, ahora de Alejandro, en su portátil.

**Hecho cuando:** todas las ejecuciones previstas están en `results/` con su run ID; existe, por
diseño, el resumen de cuántas caídas concurrentes se probaron, qué runs no tuvieron interrupción y
cuáles no tuvieron pérdida de datos; y Auditoría ha reproducido al menos una ejecución de cada tipo
desde `RUNBOOK.md`.

### Fase 5 — Recomendación, informe y vídeo
Estado: 🔶 en curso: solo falta la entrega (A3).

- [x] **Recomendar un diseño** para la carga probada, con la evidencia, los trade-offs, los límites
      y qué cambiaría la decisión (obligatorio, `CLAUDE.md` §3.2 "Decision").
- [x] Informe PDF con las secciones de `CLAUDE.md` §3.2 "Report" (portada con nombres e IDs,
      objetivos, despliegue, método, resultados con run IDs y minutos del vídeo, elección).
- [x] Repo completo: despliegue separado por diseño, scripts reales, dataset o instrucciones de
      obtención, resultados esperados de las queries, logs crudos y mapeo run ID → figura del informe.
- [x] `README.md` con prerrequisitos y versiones, cómo desplegar cada diseño en el laboratorio,
      configuración de las herramientas y enlace al vídeo.
- [x] `docs/requirements_matrix.md` sin filas en rojo (28 ✅ desde el 2026-12-13).
- [x] Vídeo de 4–7 min (máx. 10) en el laboratorio con el contenido de `CLAUDE.md` §3.2 "Video",
      subido como no listado a YouTube con el título
      `[Stage 3] Search Engine Project – bigdata-devs (ULPGC)`.
- [ ] Un solo miembro sube el PDF al campus virtual.
- [ ] Revisión de fin de fase contra el enunciado (`CLAUDE.md` §5.5): secciones del enunciado
      y de `CLAUDE.md` §3.2 que toca la fase, la evidencia de cada una, y cada hueco convertido en
      tarea. Se marca la última, con fecha y resultado, y se presenta a Tomás antes de cerrar la fase.
      **Hecha el 2026-12-13 por Javier, presentada en el chat; el enlace del vídeo, puesto ese mismo
      día, cerró su último hueco del repositorio. Se marca tras A3, lo último de la fase.** Secciones revisadas: 1 (los cinco puntos del trabajo pedido), 2.1–2.3, 3, 3.3, 4.1–4.3,
      5.1–5.3, 6.1, 6.2 y 7.1 (el vídeo, aparte). Huecos: el acceso del profesor al repositorio (A3);
      el enlace y los minutos del vídeo (A2, "Al subir el vídeo"); y los arreglos de documentación de
      la auditoría final (A2), ya hechos.

**Hecho cuando:** informe, repo y vídeo enlazados entre sí y la matriz de requisitos en verde.

### Fase 6 — Defensa
Estado: 🔲 pendiente (bloqueada por Fase 5).

- [ ] Cada miembro prepara con ayuda de IA sus 4 minutos: su contribución y una decisión de diseño o
      un resultado, y repasa las preguntas posibles sobre implementación y evidencia.

---

## Decisiones ya registradas (detalle en `DECISIONS.md`)

1. Reparto en 3 roles; Integrador Tomás con relevo de Javier; Laboratorio Alejandro y Carlos;
   Auditoría Aythami.
2. Todas las cuentas son Pro; protocolo de relevo.
3. Diseño B con MongoDB troceado (2026-12-02); Hazelcast no cabe en el tiempo. Arquitectura
   (2026-12-03): 2 trozos de 3 copias por rangos de `term`, `mongos` en cada máquina, readiness
   con los dos trozos, límite de hasta 2 máquinas.
4. Importar el Stage 2 como copia de `c15b3bf`, sin historial ni evidencia del Stage 2.
5. Copia del enunciado en `docs/assignment/`.
6. Laboratorio (arrancado en Linux) para lo oficial, portátiles (Windows) para desarrollar.
7. Corpus: lista fija con checksums; humo 20 + base 1.000 + actualización 200 (congelado tras
   medir: la base carga en ~6 min); elegidos del catálogo con semilla 2026 y mezcla natural de
   idiomas.
8. Crawlers contra copia local para la comparación; las ejecuciones aparte de "fuente real" se
   quitaron el 2026-12-08 (el enunciado no las pide). Las
   descargas automáticas van siempre al mirror oficial `gutenberg.pglaf.org`, nunca a
   www.gutenberg.org, y la copia canónica es el archivo del equipo.
9. El laboratorio se borra al reiniciar: clúster vacío cada miércoles, resultados fuera al momento,
   tres tipos de caída.
10. Herramienta del corpus aparte: `cmd/corpus`, `internal/corpus`, `internal/bookmirror`,
    carpeta `corpus/`.
11. Imágenes al laboratorio: un paquete `docker save` con todas, servido por la red local desde el
    portátil generador de carga.
12. Índice: una ficha por (palabra, libro), versiones en colecciones propias con puntero, y
    escritura en las dos versiones durante una reconstrucción.
13. Un solo binario `cmd/worker`; el oficio se elige con `-roles`; Swagger por oficio; CORS solo en
    las rutas de búsqueda; `-node` en cada log.
14. Almacén compartido de libros: Garage (S3), etiqueta `complete/<id>` con SHA-256 escrita la
    última; MinIO descartado por abandonado, GridFS y SeaweedFS descartados.
15. Una rama y un PR por subtarea, fusionado con "Rebase and merge" (nunca squash); los `wip:` van
    a la rama.
16. Lista de tareas compartida en MongoDB (lease, fencing token, hora del servidor); los
    trabajadores tiran de ella y el Control Module solo apunta y vigila.
17. Sin rama `develop`; antes de cada despliegue en el laboratorio, etiqueta anotada
    `lab-AAAA-MM-DD` en el commit de `main` desplegado, que cada `results/<run_id>/` anota.
18. Descubrimiento con Consul (cada oficio apuntado con la IP de la máquina y el puerto publicado,
    readiness por oficio) y pasarela nginx + consul-template que solo publica la API de búsqueda
    y enruta a las instancias listas.
19. IDs de tarea y de petición en el `context` (`internal/logctx`) hasta cada línea de log hecha
    con `slog.*Context`; nunca un logger por los puertos.
20. Varias máquinas: una `infra` fuera del plan de fallos (MongoDB, Garage, servidor Consul único,
    pasarela) y el resto `worker`; un fichero de clúster y `scripts/node.sh` iguales en todas.
21. Paquete del laboratorio: el repo y un fichero por imagen con su SHA-256, servido desde el
    portátil (o en un USB); cada máquina descarga con `fetch.sh` solo lo de su tipo.
22. Generador de carga (k6) y scripts de caos en un sexto ordenador del laboratorio, sin servicios
    y sin caídas.
23. Resultados esperados de las consultas calculados desde el espejo, sin el clúster, y comprobados
    por la pasarela con `control -check-queries`.
24. Resultados fuera del laboratorio: cada máquina los sube con `scripts/collect.sh send` al
    servidor del paquete, y el portátil los acepta en `results/` comprobando las sumas.
25. Diseño A: versiones completas del índice (índice y catálogo) publicadas en Garage por una
    tarea `publish`; cada instancia de búsqueda las descarga y sirve desde memoria; readiness con
    un retraso máximo T; publicación tras X segundos sin indexar o como mucho cada T_max.
26. Lista de tareas y datamart en un replica set de MongoDB, igual en los dos diseños: 3 máquinas
    de datos (`pc-1427`, `pc-1424`, `pc-1423`); Garage sin replicar en `pc-1427` (recorte del
    2026-12-02); límite, cualquier caída sin `pc-1427` y con como mucho una de las otras dos.
27. Reparto hasta la entrega: cada tarea con responsable, "Entra si", "Hecha si" y "Pasa a"; los
    cinco van a las sesiones de laboratorio.
28. Diseño del experimento: pregunta de empresa; cuatro fases por ejecución; base y C2–C4 con
    1–4 trabajadoras; medidas de §4.2 con inicio y fin; 3 repeticiones; caídas F1–F3 iguales en A
    y B.
29. El análisis de los resultados (A1) se hace con scripts de Python en `scripts/`, como en el
    Stage 2; sus tablas y CSV salen a `docs/analysis/`.
30. Recomendación: el Diseño A para la carga probada (`docs/analysis/recommendation.md`), con sus
    límites, lo que la cambiaría y lo no concluyente.
31. La página web de búsqueda de Javier entra en `web/` como extra que no puntúa: estática, solo
    la API pública de la pasarela, sin cambiar ningún servicio.
- Herencia del Stage 2: H1–H15, al final de `DECISIONS.md`.

## Preguntas abiertas / pendientes

- ~~Dónde corre el generador de carga~~: en un sexto ordenador del laboratorio (`DECISIONS.md`
  #22).
- ~~Si el espejo de libros pasa al sexto ordenador~~: sí (`DECISIONS.md` #22).
- ~~Tiempo de carga de la base en las máquinas del laboratorio~~: 37,9 s (26,4 libros/s) el
  2026-12-02 con la base común; en el portátil, ~6 min (`results/lab-2026-12-02-base/`).
- ~~Tecnología del Diseño B~~: MongoDB troceado, decidido el 2026-12-02 (`DECISIONS.md` #3).
- ~~Valores de T, X y T_max del Diseño A~~: fijados el 2026-11-29 (`DECISIONS.md` #25); se revisan
  con las medidas del laboratorio.
- ~~Readiness del Diseño A con Garage caído justo después de publicar una versión~~: decidido
  el 2026-11-29 (`DECISIONS.md` #25).
- ~~Colocación de las copias de Garage y del replica set de MongoDB, y límite de fallos
  declarado~~: decidido el 2026-12-01 (`DECISIONS.md` #26).
- ~~Qué máquina del laboratorio es `infra`~~: `pc-1427`, la de hardware distinto, para que las
  cuatro trabajadoras sean iguales (`docs/cluster/inventory.md`).
- ~~Cómo sacar del laboratorio los resultados y los logs de cada máquina sin GitHub~~:
  `scripts/collect.sh` (`DECISIONS.md` #24).
- ~~Fecha de entrega~~: domingo 2026-12-13 (calendario en "Tarea inmediata").
- Feedback del profesor sobre el Stage 2: todavía no dado; si llega y pide cambios que afecten al
  código importado, se añaden como tareas aquí.

## Inbox

*(Laboratorio y Auditoría añaden aquí sus hallazgos, con fecha, autor y qué/dónde; el Integrador
los procesa y los borra de aquí al moverlos a una fase, a una decisión o a un issue. Hacer
`git pull` antes de editar y no tocar nada fuera de esta sección.)*

*(Vacío: el barrido final de Aythami del 2026-12-11 y sus correcciones del 2026-12-12 se procesaron el
2026-12-12, en P1.)*

## Historial comprimido

*(Cuando una fase se cierre, resumir aquí en 1–2 líneas y recortar su detalle de "Fases", para que
el fichero no crezca sin límite; ver `CLAUDE.md` §5.6.)*

- **Fase 1 (2026-11-13 → 2026-11-18):**
  - qué se hizo: worker único con oficios por configuración, lista de tareas con lease en MongoDB,
    libros en Garage, Consul y una pasarela por readiness, e IDs de tarea y nodo en los logs;
  - cómo se comprobó: desplegada en 5 ordenadores del laboratorio con `node.sh` y el paquete
    (`lab-2026-11-18`);
  - detalle: `docs/plan_archive.md`.
