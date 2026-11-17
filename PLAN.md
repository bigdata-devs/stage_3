# PLAN.md — Estado del Stage 3

Fuente única de verdad del estado del proyecto. Leer siempre desde "Tarea inmediata" antes de
empezar a trabajar. Ver reglas de uso en `CLAUDE.md` §5.6. Idioma: español (documento interno).

**Objetivo final:** entregar todo lo que pide el enunciado, demostrado con evidencia trazable, para
obtener la máxima nota. La lista completa de requisitos evaluables está en `CLAUDE.md` §3.2; cada
tarea de este plan existe para cubrir alguno de ellos. Si una tarea no cubre ningún requisito, no
se hace.

---

## Tarea inmediata

**Primer miércoles de laboratorio (2026-11-18): preparar y ejecutar.** Ya no queda código de la
Fase 1; falta probarla en máquinas de verdad.

1. [x] **Docker y red, comprobado el 2026-11-17** por Tomás en otro laboratorio (no el de los
   miércoles), arrancando en Linux: `docker info` responde sin `sudo`, y una máquina del
   laboratorio descargó el manifiesto del paquete del portátil (puerto 8090) con el portátil en
   la wifi eduroam. El miércoles se repite esa prueba lo primero, porque el laboratorio cambia.
2. [ ] **Ensayo en portátiles: no se hizo** (no hubo tiempo). Consecuencia: el despliegue en
   varias máquinas se prueba por primera vez el miércoles; lo que falle va al Inbox con la salida
   exacta y se arregla para el siguiente miércoles.
3. **Miércoles (2 horas):** seguir `RUNBOOK.md`, "First lab session", por niveles:
   - nivel 1: inventario en `docs/cluster/inventory.md`, que cierra la comprobación de la Fase 0;
   - nivel 2: el clúster y los libros por 3 máquinas, que cierra el "Hecho cuando" de la Fase 1;
   - nivel 3: la traza de discovery y el tiempo de carga de la base.

   Ya preparado el 2026-11-17: la etiqueta `lab-2026-11-18` (sobre `7a715c5`, el código del
   paquete), `dist/lab-2026-11-18/` construido en el portátil de Tomás, el espejo de libros
   verificado (1.220 libros) y un borrador sin IPs de `deploy/cluster/lab.hosts` (sin subir).
   Falta copiar `dist/lab-2026-11-18/` a un USB.
4. **Después (Integrador):** procesar el Inbox y el inventario, subir `lab.hosts` y los resultados,
   y hacer la revisión de fin de la Fase 1 contra el enunciado (`CLAUDE.md` §5.5) antes de
   cerrarla.

**Integrador en este momento:** Tomás.
**Última actualización:** 2026-11-17.
**Último commit (asunto):** `docs: record the lab checks of 2026-11-17 and prepare the first session`

---

## Resumen de una línea

Fase 0 (decidir y preparar) en curso. Fase 1 en curso: la base del Stage 2 ya está importada y
adaptada a las rutas del Stage 3, y el corpus está cerrado (herramienta, selección, archivo y
tamaños). Hechos el índice nuevo, el worker único con oficios por configuración, el almacén
compartido de libros (Garage) y la lista de tareas compartida en MongoDB.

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
- [ ] **Primer miércoles de laboratorio** (Alejandro y Carlos), arrancando en Linux: si Docker está
      instalado y se puede usar sin pedir permisos especiales, si las máquinas se ven entre sí y
      desde un portátil por red (lo necesitan la copia de los libros, #8, y el paquete de
      imágenes, #11), qué puertos están abiertos, y CPU/RAM de cada una. Ya se sabe que las
      máquinas tienen internet por cable de red (visto por Tomás); falta saber si el portátil, por
      wifi, las ve. Resultado en `docs/cluster/inventory.md`. Adelantado el 2026-11-17 en otro
      laboratorio: Docker sin `sudo` sí, y una máquina llega al portátil por eduroam (puerto 8090);
      falta el resto en el laboratorio de los miércoles.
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
- [ ] Decidir la tecnología del Diseño B (**decisión de grupo**, `DECISIONS.md` #3). Necesaria
      antes de la Fase 3.
- [ ] Fecha de entrega: desconocida, más de 3 semanas a 2026-11-13. Poner fechas a las fases
      cuando se sepa.
- [ ] Revisión de fin de fase contra el enunciado (`CLAUDE.md` §5.5): secciones del enunciado
      y de `CLAUDE.md` §3.2 que toca la fase, la evidencia de cada una, y cada hueco convertido en
      tarea. Se marca la última, con fecha y resultado, y se presenta a Tomás antes de cerrar la fase.

**Hecho cuando:** enunciado y código del Stage 2 en el repo y verificados (hecho), roles
repartidos (hecho), corpus decidido (hecho, tamaños congelados en la Fase 1), máquinas del laboratorio
comprobadas, `docs/requirements_matrix.md` creado, y Diseño B decidido y registrado.

### Fase 1 — Base común (necesaria para los dos diseños)
Estado: 🔲 en curso (15 de 15 subtareas de código hechas; faltan el ensayo en portátiles, la
sesión de laboratorio que pide el "Hecho cuando" y la revisión de fin de fase).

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
- [ ] Ensayo en 2-3 portátiles con `RUNBOOK.md` (sin código; ver "Tarea inmediata").
- [ ] Revisión de fin de fase contra el enunciado (`CLAUDE.md` §5.5): secciones del enunciado
      y de `CLAUDE.md` §3.2 que toca la fase, la evidencia de cada una, y cada hueco convertido en
      tarea. Se marca la última, con fecha y resultado, y se presenta a Tomás antes de cerrar la fase.

**Hecho cuando:** un libro viaja de ingestion a search pasando por al menos 3 máquinas físicas
distintas, con logs trazables por task ID, y un mismo worker ha ejecutado los tres oficios cambiando
solo su configuración.

### Fase 2 — Diseño A: copias locales completas
Estado: 🔲 pendiente (bloqueada por Fase 1).

- [ ] `internal/indexpublisher`: construcción y publicación de versiones completas del índice.
- [ ] Cada réplica de Search sirve desde su copia local, resolviendo la versión vigente; su
      readiness depende de tener la versión publicada.
- [ ] `deploy/design-a/`: despliegue con ≥2 instancias de cada servicio en máquinas distintas.
- [ ] Documentar para el Diseño A: dónde viven documentos e índice, durabilidad, réplicas, regla de
      visibilidad de una actualización y componentes de los que sigue dependiendo el clúster.
- [ ] Matriz nodo×tarea con evidencia (task ID + nodo) de ingestion, indexing y search para cada
      worker.
- [ ] Trazas de una instancia entrando, otra saliendo del pool y otra recuperada volviendo a servir,
      con estados de salud, miembros del pool, IDs de petición y tiempo de propagación.
- [ ] Revisión de fin de fase contra el enunciado (`CLAUDE.md` §5.5): secciones del enunciado
      y de `CLAUDE.md` §3.2 que toca la fase, la evidencia de cada una, y cada hueco convertido en
      tarea. Se marca la última, con fecha y resultado, y se presenta a Tomás antes de cerrar la fase.

**Hecho cuando:** todo lo anterior funciona en el clúster del laboratorio y su evidencia está
guardada.

### Fase 3 — Diseño B: índice repartido
Estado: 🔲 pendiente (bloqueada por Fase 1 y por la decisión `DECISIONS.md` #3).

- [ ] `internal/indexstore` con la tecnología decidida.
- [ ] Particionado del índice entre nodos, con réplica de cada partición; documentar qué miembro
      guarda cada partición y cómo llega una consulta a los datos que necesita.
- [ ] `deploy/design-b/`, documentación de colocación/durabilidad/visibilidad/dependencias, matriz
      nodo×tarea y trazas de discovery, igual que en el Diseño A.
- [ ] Revisión de fin de fase contra el enunciado (`CLAUDE.md` §5.5): secciones del enunciado
      y de `CLAUDE.md` §3.2 que toca la fase, la evidencia de cada una, y cada hueco convertido en
      tarea. Se marca la última, con fecha y resultado, y se presenta a Tomás antes de cerrar la fase.

**Hecho cuando:** igual que Fase 2, con el Diseño B.

### Fase 4 — Experimentos
Estado: 🔲 pendiente (bloqueada por Fases 2 y 3).

- [ ] Antes de medir: escribir la carga de trabajo y la pregunta que responde la comparación.
- [ ] Comprobar que los dos diseños devuelven los mismos resultados para el mismo estado lógico del
      índice (fichero de resultados esperados) antes de comparar velocidad.
- [ ] Benchmarks pareados con la disciplina del Stage 2 (herencia H12) corrigiendo sus debilidades
      (H13): baseline + ≥3 configuraciones de escalado, ≥3 repeticiones, k6 en su propio nodo;
      métricas de `CLAUDE.md` §3.2 (ingestion, indexing, search, index freshness, recursos por
      nodo, recuperación).
- [ ] Antes de las ejecuciones "fuente real": el `-timeout` por defecto de la ingesta (30 s,
      `crawler.DefaultRequestTimeout`) no basta contra el mirror real. El 2026-11-14 un libro de
      12 MB (6049) necesitó más de 1 min a ~100 KB/s. Subirlo en esas ejecuciones, o decidir si el
      valor por defecto cambia, y anotar en `DECISIONS.md` lo que se elija.
- [ ] Ejecuciones de ingesta "fuente real" contra gutenberg.pglaf.org con el montón de actualización,
      aparte de la comparación y etiquetadas como tales (`DECISIONS.md` #8).
- [ ] Pruebas de caos en cada diseño, escribiendo antes línea base sana, comportamiento esperado,
      límite declarado y procedimiento de restauración: 1 nodo (obligatorio); 2–3 nodos
      concurrentes (si la topología lo permite; si no, justificar); restaurar y repetir. Lo que
      supere el límite declarado se etiqueta como *limit test*. Cada caída registra su tipo:
      parada del proceso, desconexión de red o reinicio (nodo vacío, `DECISIONS.md` #9).
- [ ] Disponibilidad e integridad medidas y reportadas **por separado** (IDs de documento,
      checksums, versiones de índice; trabajo perdido, duplicado u obsoleto).
- [ ] Cada ejecución en `results/<run_id>/` con config, logs, salida de k6, CPU/RAM/red por nodo y
      hora exacta y tipo de cada caída provocada, copiada fuera del laboratorio al terminar.
- [ ] Revisión de fin de fase contra el enunciado (`CLAUDE.md` §5.5): secciones del enunciado
      y de `CLAUDE.md` §3.2 que toca la fase, la evidencia de cada una, y cada hueco convertido en
      tarea. Se marca la última, con fecha y resultado, y se presenta a Tomás antes de cerrar la fase.

**Hecho cuando:** todas las ejecuciones previstas están en `results/` con su run ID; existe, por
diseño, el resumen de cuántas caídas concurrentes se probaron, qué runs no tuvieron interrupción y
cuáles no tuvieron pérdida de datos; y Auditoría ha reproducido al menos una ejecución de cada tipo
desde `RUNBOOK.md`.

### Fase 5 — Recomendación, informe y vídeo
Estado: 🔲 pendiente (bloqueada por Fase 4).

- [ ] **Recomendar un diseño** para la carga probada, con la evidencia, los trade-offs, los límites
      y qué cambiaría la decisión (obligatorio, `CLAUDE.md` §3.2 "Decision").
- [ ] Informe PDF con las secciones de `CLAUDE.md` §3.2 "Report" (portada con nombres e IDs,
      objetivos, despliegue, método, resultados con run IDs y minutos del vídeo, elección).
- [ ] Repo completo: despliegue separado por diseño, scripts reales, dataset o instrucciones de
      obtención, resultados esperados de las queries, logs crudos y mapeo run ID → figura del informe.
- [ ] `README.md` con prerrequisitos y versiones, cómo desplegar cada diseño en el laboratorio,
      configuración de las herramientas y enlace al vídeo.
- [ ] `docs/requirements_matrix.md` sin filas en rojo.
- [ ] Vídeo de 4–7 min (máx. 10) en el laboratorio con el contenido de `CLAUDE.md` §3.2 "Video",
      subido como no listado a YouTube con el título
      `[Stage 3] Search Engine Project – bigdata-devs (ULPGC)`.
- [ ] Un solo miembro sube el PDF al campus virtual.
- [ ] Revisión de fin de fase contra el enunciado (`CLAUDE.md` §5.5): secciones del enunciado
      y de `CLAUDE.md` §3.2 que toca la fase, la evidencia de cada una, y cada hueco convertido en
      tarea. Se marca la última, con fecha y resultado, y se presenta a Tomás antes de cerrar la fase.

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
3. Tecnología del Diseño B — **pendiente**.
4. Importar el Stage 2 como copia de `c15b3bf`, sin historial ni evidencia del Stage 2.
5. Copia del enunciado en `docs/assignment/`.
6. Laboratorio (arrancado en Linux) para lo oficial, portátiles (Windows) para desarrollar.
7. Corpus: lista fija con checksums; humo 20 + base 1.000 + actualización 200 (congelado tras
   medir: la base carga en ~6 min); elegidos del catálogo con semilla 2026 y mezcla natural de
   idiomas.
8. Crawlers contra copia local para la comparación; ejecuciones aparte de "fuente real". Las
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
- Herencia del Stage 2: H1–H15, al final de `DECISIONS.md`.

## Preguntas abiertas / pendientes

- Red entre las máquinas del laboratorio en Linux (Docker sin `sudo` y portátil alcanzable por
  eduroam ya vistos el 2026-11-17 en otro laboratorio; confirmar en el de los miércoles).
- Tiempo de carga de la base en las máquinas del laboratorio (en el portátil, ~6 min).
- Tecnología del Diseño B (Mongo sharding vs Hazelcast).
- Qué máquina del laboratorio es `infra` (`DECISIONS.md` #20): se decide con el inventario.
- Cómo sacar del laboratorio los resultados y los logs de cada máquina sin GitHub
  (`DECISIONS.md` #9 y #21). Para el primer miércoles basta un USB; resolverlo antes de la Fase 4.
- Fecha de entrega (más de 3 semanas).
- Feedback del profesor sobre el Stage 2: todavía no dado; si llega y pide cambios que afecten al
  código importado, se añaden como tareas aquí.

## Inbox

*(Laboratorio y Auditoría añaden aquí sus hallazgos, con fecha, autor y qué/dónde; el Integrador
los procesa y los borra de aquí al moverlos a una fase, a una decisión o a un issue. Hacer
`git pull` antes de editar y no tocar nada fuera de esta sección.)*

- (vacío)

## Historial comprimido

*(Cuando una fase se cierre, resumir aquí en 1–2 líneas y recortar su detalle de "Fases", para que
el fichero no crezca sin límite; ver `CLAUDE.md` §5.6.)*

- (todavía ninguna fase cerrada)
