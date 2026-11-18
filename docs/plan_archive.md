# Archivo del plan: detalle de las fases cerradas

Detalle completo de cada fase cerrada, movido aquí desde `PLAN.md` al cerrarla para que el plan
siga siendo corto (`CLAUDE.md` §5.6). Documento interno, en español. No se edita después de mover
una fase: el estado vivo está en `PLAN.md`.

## Fase 1 — Base común (necesaria para los dos diseños)
Estado: ✅ hecha (2026-11-18). "Hecho cuando" cumplido en el laboratorio:
`results/lab-2026-11-18-phase1/`.

- [x] Adaptar al Stage 3 los ficheros importados que apuntan a rutas del Stage 2 no importadas
      (2026-11-14). README con título Stage 3, aviso "work in progress" y enlaces a
      `docs/assignment/`, `PLAN.md`, `DECISIONS.md` y `CLAUDE.md`; quitadas las referencias a
      `docs/evidence/`, `docs/figures/`, `generate_charts.py` y `replicas_and_threads.md`. Los
      scripts de `test/load/` escriben **por defecto** en `test/load/results/` (borrador local,
      ignorado por git). Las ejecuciones oficiales les pasarán `results/<run_id>/` explícitamente:
      eso lo hará el arnés de benchmarks (Fase 4). Se mantienen en `.gitignore` los restos de LaTeX
      de `docs/report/`, porque el informe del Stage 3 irá ahí. Ningún `.go` cambió.
- [x] Herramienta del corpus (`DECISIONS.md` #7, #8 y #10), hecha el 2026-11-14.
      `go run ./cmd/corpus select|fetch|verify|serve`; procedimiento en `corpus/README.md`.
      Probada con el montón humo: 20 libros descargados, verificados y servidos con el mismo
      SHA-256.
- [x] Selección completa del corpus, hecha el 2026-11-14 en el portátil de Tomás (unas 2,5 h en
      total con el relanzamiento). 1.220 libros, 485.359.717 bytes: humo 20 (10,2 MB), base 1.000
      (398,7 MB), actualización 200 (76,4 MB). Se saltaron 7 candidatos que daban 404 en el mirror
      (1049, 1062, 1185, 1202, 10836, 15791, 33132); ninguno por falta de marcadores. `corpus verify`: la copia coincide byte a byte con el manifiesto.
      `corpus/manifest.csv` y `corpus/selection.json` están en git; los libros no.
- [x] Archivo canónico `boogle-corpus-mirror.tar.gz` (180 MB, comprobado desempaquetándolo y con
      `corpus verify`) subido el 2026-11-14 a la carpeta `Boogle` del Drive de Tomás. Tamaño y
      SHA-256 en `corpus/README.md`. Carpeta compartida con Javier, Alejandro y Carlos.
- [x] Carga de la base medida y tamaños congelados (2026-11-14, `DECISIONS.md` #7): 1.000 libros
      en 5 min 52 s, 0 fallos, índice de 200 MB, en el portátil de Tomás. Nuevos
      `scripts/measure_corpus_load.sh` y `deploy/compose.local-mirror.yml` (Ingestion descarga de
      la copia local). Repetir la medida el primer día que se cargue la base en el laboratorio.
- [x] Decidido cómo llegan las imágenes de Docker al laboratorio vacío (2026-11-14,
      `DECISIONS.md` #11): un paquete `docker save` con todas las imágenes, nuestras y de
      terceros, servido por HTTP desde el portátil generador de carga. Descartado GHCR porque el
      repo es privado y habría que hacer `docker login` en cada nodo cada miércoles.
- [x] Paquete del laboratorio (2026-11-16, `DECISIONS.md` #21, amplía #11):
      `scripts/bundle.sh` (build, hosts, serve, stop) crea `dist/<ref>/` con el repo de ese ref,
      un fichero por imagen y un manifiesto con SHA-256. `fetch.sh` lo descarga por HTTP o desde
      un USB y carga solo las imágenes del tipo de máquina. `scripts/lab_inventory.sh` imprime la
      fila del inventario sin necesitar Docker. Plantilla `docs/cluster/inventory.md` y sección
      "First lab session" en `RUNBOOK.md`. Probado desde `main` y desde un contenedor Linux. La
      primera etiqueta `lab-2026-11-18` se crea el día del despliegue (#17).
- [x] Formato del índice cambiado (2026-11-14, `DECISIONS.md` #12, herencia H6 y H7): un documento
      por pareja (palabra, libro) en `postings_v<n>`, versiones en colecciones propias y un
      puntero en `index_versions`; durante una reconstrucción se escribe en las dos versiones.
      Solo cambió el adaptador `internal/mongodb`, salvo que el núcleo de indexing ahora lista el
      datalake en la primera llamada a `NextBook`. 108 tests contra MongoDB 7, ninguno saltado.
      Prueba manual con el montón humo: búsqueda, AND de varias palabras y una reconstrucción que
      publica la versión 2 y conserva la 1. Carga de la base: de 5 min 52 s a 1 min 25 s (índice
      de 200 a 351 MB). `docs/mongodb.md`, `docs/architecture.md` y `docs/api_inventory.md`
      actualizados; la API pública no cambia.
- [x] Un mismo worker capaz de los tres oficios (2026-11-14, `DECISIONS.md` #13): `cmd/worker`
      con `-roles ingestion,indexing,search` y `-node` en cada línea de log; se borraron
      `cmd/ingestion`, `cmd/indexing` y `cmd/search`. Una sola imagen, `boogle-engine/worker`; el
      docker-compose mantiene los tres servicios en 7001–7003 con distinto `-roles`. Swagger pasa
      a `/swagger/<oficio>/`. Tests con MongoDB real y pila de docker-compose probada de punta a
      punta. README, `docs/` y scripts actualizados. Falta, en las fases siguientes, la evidencia
      de un mismo trabajador ejecutando los tres oficios en el laboratorio (matriz nodo×tarea).
- [x] Almacén compartido (2026-11-14, `DECISIONS.md` #14): MinIO ya no se mantiene, así que se
      usa Garage (`dxflrs/garage:v2.5.0`, S3). Adaptador `internal/objectstore` con etiqueta
      `complete/<id>` (SHA-256 de cada parte) escrita la última; los puertos del datalake reciben
      `ctx` y `StoredBook` guarda una ubicación genérica. El worker lo usa con `-object-store`; sin
      él, sigue la carpeta local. docker-compose: servicio `garage` de un nodo, sin volumen
      `datalake`. Tests contra Garage real y montón humo cargado de punta a punta. Falta, al
      montar cada diseño, Garage en varios nodos con 3 copias y su límite de fallos.
- [x] Lista de tareas compartida (2026-11-14, `DECISIONS.md` #16, herencia H8, H9 y H10):
      colección `tasks` en MongoDB con lease de 30 s, fencing token y hora del servidor. Núcleo
      `internal/tasks` (bucles que reclaman, renuevan, encadenan `index` tras `ingest` y reintentan
      con espera creciente) y adaptador `mongodb.TaskQueue`. Los oficios de ingesta e indexación
      tiran de la lista (flags `-task-attempts` y `-task-backoff`) y todos los oficios se conectan
      a MongoDB. El Control Module solo apunta y vigila (`-wait-timeout`); se borraron su
      orquestador, `internal/localstate` y el cliente de la API de indexación, y el "replay" del
      núcleo de indexación. Un libro que no coincide con su etiqueta es fallo permanente. Tests con
      MongoDB y Garage reales (0 saltados); `scripts/e2e_control.sh` (con `BASE_URL` para la copia
      local) y `scripts/e2e_compose.sh` pasan, este último apuntando un libro con la ingesta
      parada; montón humo cargado por docker-compose en 2 s. Docs y Swagger actualizados. En
      docker-compose el dueño de cada tarea es el nombre del contenedor: en el laboratorio, pasar
      `-node` con el nombre de la máquina.
- [x] Descubrimiento y readiness (2026-11-15, `DECISIONS.md` #18, herencia H11): cada oficio se
      apunta en Consul con `-consul` y `-advertise` (IP de la máquina y puerto publicado en el
      laboratorio) y Consul llama a `/health/ready/<oficio>` cada 2 s; search está listo si lee la
      versión publicada del índice. Paquetes `internal/health`, `internal/discovery` e
      `internal/consul`. Pasarela `boogle-engine/gateway` (nginx + consul-template, en
      `deploy/gateway`, sustituye a `deploy/nginx`): solo publica la API de búsqueda, sin
      traducción de rutas; 503 si no hay instancia lista. `X-Request-ID` y `X-Served-By` en cada
      respuesta y línea `[HTTP] request` en el trabajador. `scripts/trace_discovery.sh` traza
      entrada, caída (`docker kill`) y vuelta. En docker-compose: las tres fases sin ninguna
      búsqueda fallida, unos 2-3 s de propagación cada una; con MongoDB parado las instancias de
      search salen solas y vuelven; un `docker stop` se borra antes de cerrar. Tests unitarios y
      con MongoDB real (0 saltados) y `scripts/e2e_compose.sh` pasan. Nuevo `docs/discovery.md`.
      Falta en el laboratorio: Consul en varias máquinas (sin probar) y decidir cuántos servidores
      y dónde (ver Preguntas abiertas). Las trazas oficiales, una por diseño, van en las Fases 2 y
      3.
- [x] ID de nodo y de tarea en todos los logs relevantes (2026-11-15, `DECISIONS.md` #19): paquete
      `internal/logctx`; el runner cuelga `task_id`, `book_id`, `token` y `attempt` del `context`
      y el middleware HTTP `request_id`; los logs de núcleos, adaptadores y manejadores usan
      `slog.*Context`. La descarga compartida de ingestion conserva los IDs de quien la empezó
      (`context.WithoutCancel`). Regla para los siguientes cambios en `CLAUDE.md` §3.2. Probado
      en docker-compose con un libro real: `grep "book_id=11 "` sigue `ingest:11` y `index:11`
      en nodos distintos, y el `request_id` de la búsqueda une la línea de la pasarela con la de
      la instancia. Tests (0 saltados con MongoDB y Garage) y los dos e2e pasan.
- [x] Modelo de coordinación documentado (2026-11-16): nuevo `docs/coordination.md` con la tabla
      de infraestructura de soporte frente a trabajadores, la vida de un libro y qué pasa cuando
      falla cada pieza (trabajador, MongoDB, Garage, Consul, pasarela, Control), con su evidencia.
      Comprobado en docker-compose: Consul parado 23 s sin ninguna búsqueda fallida (la pasarela
      conserva la última lista); Consul vacío, los trabajadores se reapuntan en ~11 s; Garage
      parado 13 s a mitad de una ingesta, la tarea se reintenta y el libro se indexa. Límite
      anotado: una caída de Garage más larga que los reintentos (~30 s de espera) deja la tarea en
      `failed` hasta `control -retry-failed`. Enlazado desde `docs/architecture.md` y el README.
- [x] Despliegue en varias máquinas (2026-11-16, `DECISIONS.md` #20): una máquina `infra`
      (MongoDB, Garage, servidor Consul único, pasarela; fuera del plan de fallos) y el resto
      `worker` (agente cliente de Consul + `cmd/worker`). `deploy/compose.infra.yml`,
      `deploy/compose.worker.yml`, ficheros de clúster `deploy/cluster/*.hosts` (una línea por
      máquina: nombre, IP, tipo, oficios), `scripts/node.sh` y `scripts/net_check.sh`, y
      `RUNBOOK.md` con los puertos del cortafuegos de Windows. Ensayado en un portátil con la IP de
      la LAN (infra + dos trabajadores): agentes `alive`, dos libros por el clúster, búsquedas
      repartidas y un trabajador parado sale del enrutado sin búsquedas fallidas.
- [x] ~~Ensayo en 2-3 portátiles~~: no se hizo por falta de tiempo; el despliegue se probó
      directamente en el laboratorio.
- [x] Primera sesión de laboratorio (2026-11-18, etiqueta `lab-2026-11-18`, run
      `lab-2026-11-18-phase1`):
      - 1 infra (`pc-1427`) y 4 trabajadores;
      - 20 + 12 libros indexados sin fallos, cada uno por un solo nodo; 21 de 32 se indexaron en
        otra máquina distinta de la que los descargó;
      - búsquedas repartidas entre los 4;
      - `pc-1416` pasó a solo `search` cambiando únicamente `lab.hosts`: no hizo ninguna tarea
        más y siguió sirviendo búsquedas.

      Logs de las 5 máquinas en el repositorio.
- [x] Revisión de fin de fase contra el enunciado (`CLAUDE.md` §5.5), 2026-11-18. Revisados
      §2.1, §2.2, §2.3, §3.3 y §6.2 del enunciado, y los puntos de arquitectura y trazabilidad de
      `CLAUDE.md` §3.2.
      - **Con evidencia** (`results/lab-2026-11-18-phase1/`):
        - instancias de los tres oficios en 4 ordenadores distintos;
        - reclamación sin duplicados (32 libros, cada uno con una sola ingesta y una sola
          indexación);
        - libros accesibles desde otras máquinas: 21 de 32 se indexaron en otra máquina distinta
          de la que los descargó;
        - un indexador solo recibe el libro cuando ya está guardado (traza del libro 74);
        - pasarela que solo enruta a instancias listas, y entrada y vuelta automáticas en el
          grupo de rutas;
        - matriz trabajador × oficio con IDs de tarea y de petición para los 4 trabajadores;
        - cambio de oficio solo con configuración;
        - infraestructura separada de los trabajadores;
        - IDs de tarea y nodo en cada línea.
      - **Huecos y dónde van:**
        1. Las líneas de acceso de la pasarela no aparecen en el laboratorio → Fase 2.
        2. No se comprobó que las búsquedas devuelvan los resultados esperados (§2.1, §6.2) → el
           fichero de resultados esperados se adelanta a la Fase 2.
        3. No se registraron los hilos internos de cada trabajador (§2.1) → Fase 4, en los
           metadatos de cada ejecución.
        4. No hay script para sacar los resultados del laboratorio, y la salida del control no
           queda en un fichero → Fase 2.
        5. El portátil no llega al clúster, así que el generador de carga no puede estar en él →
           pregunta abierta antes de la Fase 4.
        6. Nadie fuera del Integrador ha desplegado todavía solo con `README.md` y `RUNBOOK.md`.
           Lo cubre la Fase 4, porque Auditoría reproduce una ejecución.
        7. Reanudar el trabajo tras un fallo solo está probado en docker-compose → pruebas de
           caos de la Fase 4.
      - Corregido en esta misma revisión: el RUNBOOK daba por hecho que la máquina infra se llama
        `infra`.

**Hecho cuando:** un libro viaja de ingestion a search pasando por al menos 3 máquinas físicas
distintas, con logs trazables por task ID, y un mismo worker ha ejecutado los tres oficios cambiando
solo su configuración.
