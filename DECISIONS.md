# DECISIONS.md — Registro de decisiones de diseño

Documento interno en español (ver `CLAUDE.md` §2.1). Cada entrada: fecha, decisión, alternativas
consideradas, por qué, quién la tomó/aprobó. No es el informe académico (eso vive en
`docs/report/`): aquí se guarda el razonamiento breve para poder defenderlo luego, no los
resultados de los experimentos ni las matemáticas (eso va en el informe y en `results/`).

Al final hay una sección con las **decisiones heredadas del Stage 2**, que siguen vigentes salvo
que una entrada nueva de este fichero diga lo contrario.

---

## #1 — Reparto del trabajo en 3 roles, un solo escritor de código

- **Fecha:** 2026-11-13.
- **Decisión:** una sola cuenta de Claude ("Integrador") escribe todo el código, despliegue,
  scripts de benchmark/caos y borrador del informe. Laboratorio ejecuta en el clúster físico sin
  tocar código. Auditoría revisa en solo lectura.
- **Alternativas consideradas:**
  1. Repartir el código por servicio entre varios agentes/personas (como en Stage 2).
  2. Una sola persona haciendo literalmente todo, incluidos los experimentos de laboratorio.
- **Por qué se descartaron:**
  1. Casi todo cambio del Stage 3 cruza los cuatro servicios; ya se sufrió la falta de contexto
     compartido en Stage 2 (ver auditoría de cumplimiento, fallos de integración no de código).
  2. El laboratorio exige varias máquinas físicas encendidas a la vez: es un límite físico, no de
     código, que ni la mejor cuenta de IA puede resolver sola.
- **Asignación:** Integrador Tomás Santana, con Javier Ruano como relevo (se turnan, nunca a la
  vez). Laboratorio: Alejandro Delgado y Carlos Montesdeoca. Auditoría: Aythami Lorenzo. Estos tres
  se repartieron por sorteo aleatorio el 2026-11-13, a petición de Tomás.
- **Aprobado por:** Tomás, en nombre del grupo.

## #2 — Plan de Claude del equipo: Pro para todos, con protocolo de relevo

- **Fecha:** 2026-11-13.
- **Decisión:** ninguna cuenta del equipo tiene Max; todas son Pro. Se asume que el Integrador se
  quedará sin cupo a media tarea y se define un protocolo de relevo entre cuentas (`PLAN.md`,
  sección "Protocolo de relevo entre cuentas").
- **Alternativa considerada:** que una persona concreta contrate Max para evitar el relevo.
- **Por qué se descartó (de momento):** no es necesaria si `PLAN.md`/`DECISIONS.md` se mantienen
  correctos y precisos en todo momento, y ese rigor hacía falta igualmente.
- **Consecuencia directa:** las reglas de actualización de `PLAN.md` (`CLAUDE.md` §5.6) son
  obligatorias sin excepción, y cada subtarea termina con `git push`, porque el relevo ocurre entre
  ordenadores distintos.

## #3 — Tecnología del Diseño B

- **Fecha:** 2026-12-02. **Decidida por:** Javier (Integrador), con el plan de entrega del
  2026-12-13 en la mano.
- **Decisión: MongoDB troceado (sharding).** El índice del Diseño B se reparte por término entre
  varios trozos (shards), cada uno con sus copias, y la búsqueda consulta a través del enrutador
  `mongos`, que reparte cada consulta entre los trozos que tienen sus términos. La arquitectura
  concreta (cuántos trozos, en qué máquinas, la clave de reparto, la readiness) se decidió el
  2026-12-03, al empezar la Fase 3 ("Arquitectura", abajo).
- **Por qué:**
  - el formato del índice ya es una ficha por par término-libro (H6 y H7, concretadas el
    2026-11-14), que se puede repartir por término, y la búsqueda del Stage 2 ya lee de MongoDB.
    El trabajo es sobre todo de despliegue: servidores de configuración, trozos y `mongos`. Unas
    12–16 horas;
  - Hazelcast sí tiene cliente oficial en Go, pero exige un clúster Java nuevo (imagen, cómo se
    encuentran sus miembros entre máquinas Windows y Linux), un modelo de datos nuevo y adaptadores
    nuevos para indexar y buscar. Unas 30 horas, que no caben antes de la entrega;
  - es una arquitectura distinta de verdad a la del Diseño A: allí cada instancia tiene una copia
    entera en memoria, aquí el índice está partido y cada consulta se reparte. El enunciado dice
    que ningún producto puntúa por sí mismo, y el riesgo de que parezca "solo una base de datos"
    se cubre explicando y midiendo el reparto.
- **Opciones que había:**
  1. **MongoDB replica set + sharding.** Reutiliza casi todo `internal/mongodb` del Stage 2;
     menor riesgo de ingeniería con el tiempo disponible. Obliga a cambiar antes el formato del
     índice (ver herencia H6 y H7 abajo).
  2. **Hazelcast.** Es el ejemplo que da el propio enunciado (§3.2), pero introduce una dependencia
     Java en un proyecto Go: los servicios se conectarían como clientes a miembros Hazelcast en JVM.
- **Nota:** el enunciado dice explícitamente que los ejemplos son puntos de partida, no obligación
  ("Groups may use, adapt, or replace them").
- **Arquitectura (2026-12-03).** Propuesta por Claude y aprobada por Tomás (Integrador) en el chat,
  antes de escribir código (`CLAUDE.md` §5.2). Concreta §2.3 del enunciado para el Diseño B.
  1. **Dos trozos, cada uno un replica set de 3 miembros:**
     - **`rs0`** es el replica set `boogle` de #26 (`pc-1427` primario preferente, `pc-1424`,
       `pc-1423`), arrancado como trozo (`--shardsvr`). Es el trozo primario de la base de datos:
       guarda sin trocear la lista de tareas, el datamart, los `books_v<n>` y los punteros, y además
       la primera mitad de cada `postings_v<n>`;
     - **`rs1`**, nuevo, en `pc-1415` (primario preferente), `pc-1416` y `pc-1427`: la otra mitad.

     Así cada trabajadora guarda solo una parte del índice: `pc-1424` y `pc-1423`, la de `rs0`;
     `pc-1415` y `pc-1416`, la de `rs1`. Solo `pc-1427` tiene las dos.
  2. **Clave de reparto: `{term: 1}`, por rangos.** Con hash, MongoDB no admite el índice único
     `{term, book_id}` (#12). Cada `postings_v<n>` se trocea al crearla, antes de recibir fichas, y
     se parte en **un término fijo**: el que deja la mitad de las fichas de la base a cada lado,
     calculado desde el espejo y fijado en la configuración del Diseño B. La mitad baja va a `rs0` y
     la alta a `rs1`. **El balanceador va apagado**, para que se sepa siempre qué máquina guarda
     cada rango (§2.3) y la colocación sea la misma en cada ejecución.

     **Reequilibrado (2026-12-08, decidido por Tomás): no se mide; el informe justifica por qué el
     B no reequilibra.** El ejemplo B del enunciado (§3.2) pide medir el efecto del reequilibrado,
     pero es un ejemplo, y este diseño lo descarta a propósito:
     - con el balanceador apagado y el corte fijo, la colocación que imprime `status` vale para
       toda la ejecución, y las búsquedas de un trozo y las de los dos se pueden comparar (#28);
     - con el corpus de la prueba no hace falta: tras la actualización quedó un 51,6 % de las fichas
       en `boogle` y un 48,4 % en `boogle-rs1` (`results/lab-2026-12-07-fault-b/README.md`);
     - medir un `moveChunk` pediría tiempo de la sesión de reserva del viernes 11, que es para
       repetir lo que falle, y movería justo lo que las ejecuciones mantienen fijo.

     En el informe, un catálogo que crezca de forma desigual sale como límite del B y como algo
     que podría cambiar la decisión (§4.3).
  3. **Servidores de configuración:** un replica set aparte de 3 miembros en `pc-1427`, `pc-1424` y
     `pc-1423`. La imagen es `mongo:7`, que no admite que un trozo haga también de servidor de
     configuración (llegó en la 8.0).
  4. **`mongos` en las cinco máquinas.** Cada proceso usa el de su propia máquina (`MONGO_URI`
     local), sin enrutador único: si cae una máquina, cae su `mongos` con sus trabajadores, como el
     Garage local de la colocación original de #26. El control usa el de `pc-1427`.
  5. **Lectura de la búsqueda:** `readConcern: majority`, `readPreference: primaryPreferred`, y sin
     resultados parciales (`allowPartialResults` apagado). Una consulta de varias palabras va solo a
     los trozos que tienen sus términos, y `mongos` junta las fichas.
  6. **Regla de visibilidad.** Un libro se ve cuando su ficha en `books_v<n>` pasa a
     `status=published` con mayoría. El indexador ya la escribe la última, después de todas sus
     fichas, así que nunca se ve un libro a medias. No hay publicación: la regla de X y T_max va
     apagada (#25, paso 3) y la búsqueda lee de MongoDB (`SEARCH_INDEX=datamart`). Se espera una
     frescura de segundos, frente a los ~34 s a ~2,5 min del Diseño A.
  7. **Readiness de la búsqueda:** lista si su `mongos` responde y una consulta de prueba que toca
     los dos trozos (un término de cada mitad de la versión vigente) sale bien dentro de un tope.
     Si un trozo no se puede leer, no está lista: nunca devuelve resultados incompletos sin avisar
     (`CLAUDE.md` §2.4, L). Es un fallo compartido, así que todas las instancias salen de la
     pasarela a la vez: es el precio del índice compartido, y se mide.
  8. **Límite de fallos declarado del Diseño B:** sigue funcionando (ingesta, indexación y búsqueda)
     con cualquier combinación que **no incluya `pc-1427` y tenga como mucho una de {`pc-1424`,
     `pc-1423`} y una de {`pc-1415`, `pc-1416`}**, es decir, **hasta 2 máquinas**.
     - **Limit tests:** tres máquinas, o las dos de una pareja. Con una pareja caída, su trozo
       pierde la mayoría: su mitad del índice no se puede escribir y la indexación se para, pero la
       búsqueda sigue leyendo del secundario de `pc-1427` (`primaryPreferred`). Si caen `pc-1424` y
       `pc-1423`, también se paran la lista de tareas y los servidores de configuración, como en el
       Diseño A.
     - **Fuera del límite:** `pc-1427`, por la pasarela, el servidor Consul y Garage (#26).
     - El Diseño A aguanta hasta 3 máquinas. Repartir el índice baja el número de caídas que se
       aguantan con 5 máquinas, y es una de las diferencias que la comparación reporta (§4.3).
  9. **Lo que queda en una sola máquina:** lo mismo que en el Diseño A (pasarela, servidor Consul y
     Garage en `pc-1427`). `pc-1427` lleva además un miembro de cada replica set, un servidor de
     configuración y su `mongos`. Es la máquina más fuerte (12 hilos, 31 GiB), pero hay que poner
     un tope a la caché de WiredTiger de cada `mongod` (con varios por máquina, el valor por
     defecto se queda con media RAM cada uno) y medir su CPU (§4.2). Si se satura con las
     búsquedas, se reparten las lecturas entre las copias.
  10. **Diferencias inevitables con el Diseño A** (§4.1), que van al informe: en el B todo MongoDB
      pasa por `mongos`, también la lista de tareas, y hay más procesos de MongoDB en las máquinas
      medidas. Como ningún contenedor tiene límites de CPU, las trabajadoras del B comparten la
      CPU con más procesos que las del A (#28, "Implementación, hilos y CPU de cada ejecución").
- **Comparación de dónde vive el índice:**

  | | Diseño A (#25) | Diseño B |
  |---|---|---|
  | Índice que se sirve | entero, en la memoria de cada instancia de búsqueda | en MongoDB, partido por término en 2 trozos de 3 copias |
  | Una consulta | en el proceso, sin red | por red: `mongos` y uno o dos trozos |
  | Frescura | ~34 s tras una tanda, hasta ~2,5 min | segundos |
  | Sin MongoDB | sigue respondiendo, atrasada | sin búsqueda |
  | Límite declarado | hasta 3 máquinas | hasta 2 máquinas |

- **Alternativa descartada: los dos trozos en las tres máquinas de datos.** Mantendría el límite de
  3 máquinas, pero cada una de ellas guardaría el índice entero: solo se repartiría qué primario
  escribe cada mitad, y eso apenas se distingue de un índice copiado.
- **Por comprobar al implementar:** a través de `mongos`, `$$NOW` y la hora de `hello` podrían salir
  del reloj de la máquina de cada `mongos`, no del primario. Los leases (#16) dependen de esa hora.
  Se comprueba en el ensayo; si es así, se mira en el laboratorio que las cinco máquinas estén
  sincronizadas (NTP) y se declara.
- **Implementación, paso 1 (2026-12-03): el despliegue del clúster troceado.** Tomás aprobó en el
  chat la propuesta.
  1. **Cómo se elige.** `DESIGN=b` carga `deploy/design-b/design.env`, con `MONGO_SHARDED=yes`,
     `SEARCH_INDEX=datamart`, `PUBLISH_QUIET=0s` y los topes de caché (2 GB por trozo y 0,5 GB por
     servidor de configuración). Todo lo del B vive en `deploy/design-b/` y en ramas de `node.sh`
     que solo se activan con `MONGO_SHARDED=yes`.
  2. **Fichero de máquinas.**
     - `data` sigue marcando los miembros de `boogle`; en el B, esas máquinas llevan además su
       servidor de configuración (`config=`, 27019 por defecto).
     - Marca nueva `rs1` para los miembros de `boogle-rs1` (`mongo1=`, 27018 por defecto). Su
       primera línea de trabajadora es el primario preferente.
     - `rs1` sin el Diseño B, o el Diseño B sin máquinas `rs1`, es un error al arrancar.
  3. **Compose.** Cada `mongod` escucha en 27017 dentro de su contenedor (`--port 27017`, porque
     `--shardsvr` y `--configsvr` cambian el puerto por defecto), y el fichero de máquinas fija el
     publicado. Cada máquina lleva su `mongos` sin publicar, y su trabajador espera a que esté sano.
     `MONGO_URI` pasa a ser `mongodb://mongos:27017/`.
  4. **Montaje.** El orden de siempre:
     - `data` en cada máquina con miembros;
     - `init` una vez en la infra: inicia los tres replica sets y espera a cada primario, arranca su
       `mongos`, añade los dos trozos, deja `boogle` como trozo primario de la base y apaga el
       balanceador. Repetido, no cambia nada;
     - `up` en todas.

     `status` en la infra enseña los tres replica sets, los trozos y el balanceador.
  5. **Paquete y red.** Las máquinas `rs1` sin `data` descargan el paquete con `worker,data`, por la
     imagen de MongoDB. `net_check.sh` comprueba también los puertos de `boogle-rs1` y, con
     `DESIGN=b`, los de los servidores de configuración.
  6. **El Diseño A no cambia.** `node.sh env` da exactamente la misma salida que antes con
     `lab.hosts` y con `single-host.example.hosts`, y `net_check.sh` solo comprueba en él los puertos
     de siempre.
- **Comprobado (paso 1), en el portátil de Tomás (2026-12-03).** Docker Desktop, con
  `deploy/cluster/single-host-b.hosts`: la misma colocación que el laboratorio en un solo ordenador
  (`b-infra`, `b-w1`…`b-w4`), con nueve `mongod`, cinco `mongos` y la caché al mínimo. Las imágenes
  se reconstruyeron desde `main` antes del ensayo.
  - `data`, `init` (45 s) y `up` dejan los tres replica sets con su primario, los dos trozos, el
    balanceador apagado, cinco agentes `alive` y cuatro búsquedas en la pasarela. `boogle-rs1`
    empieza con primario en la infra y pasa solo a `b-w3`, su preferente.
  - **Montón humo por `mongos`:** 20 libros en 5 s, sin fallos, y `-check-queries` da 29 de 29,
    repartidas entre las cuatro búsquedas (8, 7, 7 y 7). Todo queda sin trocear en `boogle` (133.200
    fichas en `postings_v1`), como corresponde a este paso.
  - **Primario de `boogle` parado** (`docker stop`) y 10 libros de la base cargados a la vez: 10
    indexados, ninguno fallido. La búsqueda sigue respondiendo `200`, el catálogo tiene 30 libros
    publicados, y al volver con `node.sh up` el miembro de la infra recupera el primario.
  - **Primario de `boogle-rs1` parado:** otro primario en ~1 s y la búsqueda sigue respondiendo; al
    volver, `b-w3` recupera el primario.
  - **Volúmenes viejos.** El primer intento con los nombres `infra`, `w1`… chocó con volúmenes de
    un ensayo del 2026-11-16 que seguían en el portátil: Consul se negó a arrancar ("server has been
    offline for more than … 168h"), y el `mongod` de la infra traía una base `boogle` antigua, que
    pasó a la lista de bases del clúster. Por eso el ensayo del B usa nombres propios. En el
    laboratorio no pasa: cada sesión empieza borrando los volúmenes (`RUNBOOK.md`).
  - **`$$NOW` a través de `mongos`: sin resolver.** En el portátil no se puede comprobar, porque
    todos los contenedores comparten reloj. La documentación de MongoDB 7.0 dice que `$$NOW` vale lo
    mismo en todo el despliegue, pero no qué reloj se lee; tampoco aclara si el `localTime` de
    `hello` es el de `mongos`. Queda para la S2: comparar la hora de las cinco máquinas (`chronyc
    tracking` o `date` a la vez) antes de medir, y declararlo.
- **Implementación, paso 2 (2026-12-03): cada `postings_v<n>` troceada al crearla.** Tomás aprobó en
  el chat la propuesta.
  1. **Término de corte: `lentement`.** Lo calcula `go run ./cmd/corpus split-term -set base` desde
     el espejo, con el mismo oráculo que los resultados esperados (#23). Recorre los términos en
     orden y elige el corte que deja la diferencia mínima de fichas a cada lado: 3.003.880 por
     debajo y 3.003.907 desde él. Cuenta fichas (pares palabra-libro), no apariciones, porque eso es
     lo que se guarda. Va fijo en `deploy/design-b/design.env` (`MONGO_POSTINGS_SPLIT_TERM`), así
     que la colocación es la misma en cada ejecución.
  2. **Zonas.** `init` añade `boogle` a la zona `postings-lower` y `boogle-rs1` a `postings-upper`.
     Al preparar una versión nueva (el esquema inicial y cada reconstrucción), el adaptador de
     MongoDB fija los rangos `MinKey`→`lentement` (`postings-lower`) y `lentement`→`MaxKey`
     (`postings-upper`) y luego trocea la colección vacía con `{term: 1}`. Con las zonas puestas
     antes, `shardCollection` crea ya cada trozo inicial en su `rs`, sin mover nada y con el
     balanceador apagado. Los tres comandos se pueden repetir sin efecto, así que las cuatro
     trabajadoras pueden hacerlo a la vez.
  3. **Sin código nuevo del Diseño A ni paquete nuevo.** Es un paso más de `internal/mongodb` al
     crear las colecciones de una versión, y solo se hace si hay término de corte
     (`MONGO_POSTINGS_SPLIT_TERM`, que el Diseño A no define). No hace falta `internal/indexstore`:
     las búsquedas e indexaciones son las mismas consultas, y `mongos` las reparte.
  4. **Lecturas.** `readConcern: majority` y `writeConcern: majority` ya venían de #26. En el B,
     `MONGO_URI` añade `readPreference=primaryPreferred`, para todas las lecturas de la máquina
     (también la lista de tareas, cuyas reclamaciones son escrituras y van siempre al primario).
  5. **Readiness, sin cambios en el código.** La comprobación `published_index` ya lee una ficha de
     `postings_v<n>` sin filtro. En una colección troceada, `mongos` manda esa lectura a los dos
     trozos y falla si uno no responde (`allowPartialResults` apagado), así que la búsqueda solo
     está lista mientras se pueden leer los dos.
- **Comprobado (paso 2), en el portátil de Tomás (2026-12-03).** Volúmenes nuevos, imágenes
  reconstruidas desde la rama y `single-host-b.hosts`. `gofmt`, `go vet` y `go test ./...` limpios
  (los de MongoDB, contra un replica set de usar y tirar).
  - `postings_v1` troceada desde el principio: `MinKey`→`lentement` en `boogle` y
    `lentement`→`MaxKey` en `boogle-rs1`. Las cuatro trabajadoras lo hicieron a la vez sin error.
  - **Montón humo:** 29 de 29. Fichas por trozo: 67.638 en `boogle` y 65.562 en `boogle-rs1`.
    De las 29 consultas, 19 van a un solo trozo, 9 a los dos y 1 no tiene términos.
  - **Limit test, `boogle-rs1` sin mayoría** (sus miembros de `b-w3` y `b-w4` parados a las
    21:00:03 UTC, queda el secundario de la infra): búsqueda `200` y 29 de 29, leyendo del
    secundario. Tres libros de la base cargados con `-wait-timeout 60s`: `pending=3` al acabar el
    plazo, porque su mitad del índice no se puede escribir. Al volver los dos miembros (21:01:31),
    los tres se publican en 13 s, sin fallos.
  - **Todo `boogle-rs1` parado** (21:03:22): las cuatro búsquedas dejan de estar listas
    (`published_index` falla por tiempo en `postings_v1`) y la pasarela responde `503`. Antes,
    una petición que ya estaba en curso cuando cayó el trozo devolvió `500`: es el hueco entre la
    caída y la salida de la pasarela, que se mide en la S2. Al volver (21:03:47), las cuatro
    vuelven a estar listas a los 14 s. `-check-queries` da las 29 consultas con las respuestas
    esperadas más los tres libros nuevos. Ninguna pierde nada: en "house", el libro 1080 queda
    fuera de la página de 20 porque ahora hay 22.
  - **El Diseño A no cambia:** `node.sh env` da la misma salida que en `main` con `lab.hosts` y
    `single-host.example.hosts`.
- **Implementación, paso 3, PR (a) (2026-12-04): la S2 preparada.** Tomás aprobó en el chat la
  propuesta.
  1. **Fichero de máquinas propio, `deploy/cluster/lab-b.hosts`.** Las cinco máquinas de
     `lab.hosts` con `DESIGN=b`: `data` en `pc-1427`, `pc-1424` y `pc-1423`; `rs1` en `pc-1427`,
     `pc-1415` (primario preferente) y `pc-1416`. Va aparte para que cada diseño tenga su
     configuración (§6.2) y para que la S3 pueda desplegar los dos con el mismo paquete.
  2. **El paquete lleva todos los ficheros de máquinas.** `bundle.sh build` y `bundle.sh hosts`
     copian cada `deploy/cluster/lab*.hosts` y su lista (`hosts.txt`); `fetch.sh` los actualiza
     todos. Un paquete viejo, sin `hosts.txt`, sigue trayendo solo `lab.hosts`.
  3. **`node.sh status` deja la evidencia en cada ejecución.** En la infra del B enseña también:
     - **dónde vive el índice**: los trozos de cada `postings_v<n>` con su rango y su `rs`, y las
       fichas de cada trozo (§2.3, "index placement");
     - **los relojes**: la diferencia de la hora de cada miembro de los dos trozos con la de la
       infra, medida con `hello`, y su ida y vuelta. Cubre las cinco máquinas, así que responde en
       la S2 a lo de `$$NOW`: si la diferencia es de milisegundos, da igual qué reloj lea `mongos`
       para leases de 30 s.

     `collect.sh send` ya guarda la salida de `status`, así que las dos cosas quedan en la carpeta
     de cada ejecución sin pasos de más.
  4. **Sección de la S2 en `RUNBOOK.md`**, con la forma de la S1: `lab-2026-12-09-design-b`
     (humo y base, colocación, matriz), `-discovery-b` (la traza con `pc-1416`, quitando solo su
     trabajador y dejando su miembro de `boogle-rs1`) y `-fault-b` (`pc-1415`, trabajadora y
     primario de `boogle-rs1`, pierde todos sus contenedores a mitad de la tanda de
     actualización).
     El 2026-12-04 la S2 pasa al lunes 7, justo después de la S1: etiqueta `lab-2026-12-07-2` y
     ejecuciones `lab-2026-12-07-design-b`, `-discovery-b` y `-fault-b` (`PLAN.md`).
- **Comprobado (paso 3, PR (a)), en el portátil de Tomás (2026-12-04).** La sección entera, al pie
  de la letra, con `single-host-b.hosts` (`b-w3` hace de `pc-1415` y `b-w4` de `pc-1416`), con
  volúmenes nuevos e imágenes de la rama.
  - **Arranque:** `init` en 44 s. `status` da los tres replica sets, las zonas, los dos trozos
    vacíos de `postings_v1` en su sitio, los relojes (0–1 ms, el mismo ordenador) y las cuatro
    búsquedas en la pasarela antes de cargar nada.
  - **`design-b`:** humo 20 libros en 6 s y 29 de 29; base 1.000 libros en 5 min 46 s, sin fallos
    (nueve `mongod` en un portátil: no se compara con el laboratorio), y 29 de 29 repartidas entre
    las cuatro búsquedas. Fichas: 3.071.518 en `boogle` y 3.069.469 en `boogle-rs1`. La matriz
    nodo×tarea sale con las cuatro trabajadoras haciendo los tres oficios, ninguna tarea repetida.
  - **`discovery-b`:** entrada, salida y vuelta de `b-w4` sin ninguna petición fallida; los tiempos
    del portátil no cuentan (Git Bash, `trace_discovery.sh`).
  - **`fault-b`:** `b-w3` pierde sus cuatro contenedores (trabajador, Consul, `mongos` y su miembro
    de `boogle-rs1`) con 53 libros indexados. `boogle-rs1` pasa el primario a la infra, la búsqueda
    sigue respondiendo `200`, y las otras tres trabajadoras no registran ni un aviso. 27 tareas se
    reclaman (`attempts: 2`) entre 23 y 65 s después, al caducar sus leases. La tanda acaba con
    `indexed=200 failed=0`, ninguna tarea sin terminar, y 29 de 29 con los tres montones. Con
    `up`, `b-w3` recupera el primario de `boogle-rs1` en 18 s y vuelve a la pasarela.
  - `bundle.sh`/`fetch.sh`: con un paquete de prueba en una carpeta, `fetch.sh` actualiza
    `lab.hosts` y `lab-b.hosts`; sin `hosts.txt`, solo `lab.hosts`; un nombre raro en la lista se
    rechaza.
- **Corrección (2026-12-04): los servidores de configuración guardaban sus datos fuera del
  volumen.** Con `--configsvr`, `mongod` usa `/data/configdb`, no `/data/db`; la imagen `mongo:7`
  lo declara como volumen anónimo, así que el volumen con nombre `mongo-config-data` (montado en
  `/data/db`) no se usaba. Se vio al volver a levantar el ensayo con `node.sh up` tras un
  `node.sh down`: cada contenedor nuevo traía un `/data/configdb` vacío, los servidores de
  configuración no tenían su replica set ("no replset config has been received") y los trozos se
  quedaban esperando al arrancar. `docker kill` y `docker start` (los ensayos de los pasos 1 y 2, y
  las caídas del `RUNBOOK.md`) conservan el contenedor y su volumen anónimo, por eso no salió antes.
  - **Arreglo:** `--dbpath /data/db` en `mongo-config` (`deploy/design-b/compose.data.yml`). Los
    trozos no cambian: `--shardsvr` sigue usando `/data/db`.
  - **Comprobado en el portátil:** clúster nuevo con el arreglo y los tres montones cargados (1.220
    libros, sin fallos). Los datos de `boogle-config` quedan en `mongo-config-data` y
    `/data/configdb` vacío. Tras `node.sh down` en las cinco máquinas (ningún contenedor) y volver
    a levantarlo, `boogle-config` conserva su replica set, `-check-queries` da 29 de 29 con los tres
    montones, la colocación del índice es la misma y las cuatro búsquedas vuelven a la pasarela.
  - **Arranque en frío del clúster entero:** al arrancar, un trozo que ya pertenece al clúster
    espera a leer su identificador de los servidores de configuración, con mayoría; `data` y `up`
    esperan a que esté sano. Con `up` máquina a máquina, la infra espera a servidores de
    configuración que todavía no están arrancados y falla a los ~2 min (luego todo acaba sano solo).
    Con `data` a la vez en las cinco y `up` después, vuelve entero en 85 s. Queda escrito en
    `RUNBOOK.md` §4. No afecta a las sesiones (cada una empieza con las máquinas limpias) ni a una
    máquina que vuelve tras una caída (las demás tienen la mayoría).
- **Implementación, paso 3, PR (b) (2026-12-04): `docs/design_b.md`.** La página del Diseño B,
  con las secciones de `docs/design_a.md` (§2.3 del enunciado) y una más: cómo llega una consulta a
  sus datos. Lo comprobado con `explain` en el ensayo del portátil (1.220 libros):
  - la búsqueda va solo a los trozos de sus términos (`alice` a `boogle`, `whale` a `boogle-rs1`,
    `alice whale` a los dos). Cada trozo hace el `$match` y un `$group` parcial;
  - **la mezcla va siempre en el trozo primario, `boogle`**: junta los grupos, filtra y hace el
    `$lookup` a `books_v<n>`, que vive allí sin trocear. Así que toda búsqueda con resultados pasa
    por `boogle`, y con `primaryPreferred` por su primario, `pc-1427`. Es un coste a medir (CPU de
    `pc-1427`, §4.2) y un punto para la defensa;
  - cada trozo guarda ~114 MB de fichas comprimidas y ~0,8 GB de índices, de los que ~210 MB son el
    índice `{term: 1}` que crea `shardCollection` en una colección vacía, que sobra porque
    `{term: 1, book_id: 1}` ya empieza por `term`. Se quita en la corrección siguiente.
  - **Por comprobar en el laboratorio:** la frescura (todos los libros del espejo ya estaban
    cargados, se mide en los experimentos), la búsqueda con `pc-1424` y `pc-1423` caídos (los
    servidores de configuración sin mayoría) y los relojes.
- **Corrección (2026-12-04): el índice de la clave de reparto.** Tomás aprobó en el chat quitar el
  índice `{term: 1}` que sobraba. Al preparar una versión, `prepareVersionCollections` crea ahora
  primero sus índices y después trocea `postings_v<n>`. `shardCollection` encuentra ya el índice
  único `{term: 1, book_id: 1}`, que empieza por la clave, y lo usa como índice de la clave en vez
  de crear otro. Es válido: un índice único en una colección troceada tiene que empezar por la
  clave de reparto. El Diseño A no trocea y no cambia.
  - **Comprobado en el portátil:** pruebas de `internal/mongodb` contra un replica set de usar y
    tirar, sin ninguna saltada. Ensayo nuevo con humo y base:
    - cada trozo tiene solo `_id`, `term_1_book_id_1` y `book_id_1`, y la clave sigue siendo
      `{term: 1}`, con los dos trozos en su sitio;
    - 29 de 29 con `alice` y `whale` dirigidas como antes, y 0,56 GB de índices por trozo con
      1.020 libros;
    - la base tardó 4 min 24 s, frente a 5 min 46 s antes. Es una sola medida en el portátil, solo
      orientativa: la indexación se compara en los experimentos.
  - **Cuidado al probar:** las pruebas de `internal/mongodb` borraban la base de `MONGO_URI` (por
    defecto `boogle` en `localhost:27017`). El 2026-12-04, un `go test ./...` con el
    `boogle-engine` local de Tomás arrancado borró su base `boogle`; no se pudo recuperar. Queda
    resuelto en la corrección siguiente.
- **Corrección (2026-12-04): las pruebas usan su propia base.** Tomás lo aprobó en el chat. Solo
  cambian ficheros `_test.go`:
  - las pruebas de `internal/mongodb` usan siempre la base `boogle_mongodb_test`, como ya hacían
    las de `cmd/worker` (`boogle_indexing_bridge_test`, `boogle_search_bridge_test`). `MONGO_URI`
    sigue eligiendo el servidor;
  - **red de seguridad:** el borrado de las pruebas, en los dos paquetes, se niega a borrar una
    base cuyo nombre no acabe en `_test`, y la prueba falla con un mensaje claro.
  - **Comprobado:** contra un replica set de usar y tirar con un documento de control en
    `boogle`, `go test ./...` pasa entero, sin pruebas saltadas, y el documento sigue ahí. Con el
    nombre forzado a `boogle`, las pruebas fallan con "refusing to drop database" y no borran
    nada.
  - Las pruebas siguen necesitando un replica set: contra un MongoDB suelto (el `boogle-engine`
    local), tres fallan por `readConcern: snapshot`, pero ya no tocan ninguna base de verdad.
- **En el laboratorio (2026-12-07, S2): la caída del primario de un trozo, y el tiempo de
  elección.** En `lab-2026-12-07-fault-b` se mató `pc-1415`, trabajadora y primario de `boogle-rs1`,
  a mitad de la carga `update`:
  - las búsquedas no se cortaron: 4.848, todas `200`, leyendo del secundario
    (`primaryPreferred`);
  - **ninguna tarea de indexación terminó durante 10 s**, hasta que `pc-1427` ganó la elección
    (caída a las 11:35:16, elección a las 11:35:26,8). Cada libro escribe en las dos mitades, así
    que sin primario en una de ellas no termina ninguno. Los 10 s son `electionTimeoutMillis`, por
    defecto en MongoDB;
  - la carga terminó con `indexed=200 failed=0`.

  **Decisión (Tomás, 2026-12-07): `electionTimeoutMillis` se queda en 10 s,** el valor por defecto,
  y la pausa se explica en el informe. Bajarlo (2–5 s) sería seguro con 1 ms entre máquinas, pero
  exige tocar `node.sh init`, volver a ensayar y cambiar el paquete dos días antes de medir, y solo
  acorta un número sin cambiar lo que se demuestra. No es solo del B: si cae el primario de
  `boogle` (`pc-1427`), los dos diseños paran la indexación igual. La diferencia es que en el B hay
  dos primarios cuya caída la para (`boogle` y `boogle-rs1`) y en el A uno. Las caídas de la S3
  (#28) no matan ningún primario salvo en F3 (ver allí).
- **Relojes medidos (2026-12-07, S2):** `node.sh status` da como mucho **1 ms** de desfase entre
  los miembros de los dos trozos y `pc-1427`, antes y después de las pruebas (`chronyc` midió unos
  6 µs en la S1). Para los leases de 30 s de #16 da igual que los cuente el reloj del `mongos` de
  cada máquina o el del primario.

## #4 — Cómo se trae el código del Stage 2

- **Fecha:** 2026-11-13.
- **Decisión:** copia del estado de `stage_2` en `main` (commit `c15b3bf`, idéntico a
  `origin/main`), hecha con `git archive` (solo lectura sobre `stage_2`), en un único commit
  `chore: import stage 2 codebase as baseline`, **sin** el historial del Stage 2.
- **Qué se excluye y por qué:** todo lo que es evidencia o entregable del Stage 2, no código:
  `docs/report/`, `docs/evidence/`, `docs/figures/`, `cmd/control/results/`, `test/load/results/`,
  `scripts/generate_charts.py` (dibuja las figuras del Stage 2 a partir de `docs/evidence/`) y
  `docs/replicas_and_threads.md` (ya estaba desactualizado en el Stage 2: habla de un mutex donde
  el código usa un lease). Todo sigue consultable en `../stage_2/`.
- **Alternativa considerada:** fusionar el historial del Stage 2 en este repo.
- **Por qué se descartó:** mete 152 commits ajenos al Stage 3 en `git log`, y el protocolo de
  relevo se basa en leer `git log`; no aporta nota. La procedencia queda registrada aquí y en el
  mensaje del commit (hash `c15b3bf`).

## #5 — Copia del enunciado dentro del repo

- **Fecha:** 2026-11-13.
- **Decisión:** `docs/assignment/stage_3_instructions.md` (versión en Markdown que usa el agente) y
  `docs/assignment/stage_3_instructions.pdf` (original).
- **Por qué:** el relevo entre Tomás y Javier ocurre en ordenadores distintos; el agente necesita
  el enunciado aunque el otro ordenador no tenga `Proyecto/Instructions/`.

## #6 — Uso del hardware

- **Fecha:** 2026-11-13.
- **Decisión:** las ejecuciones oficiales (benchmarks, caos) y el vídeo se hacen en las ~5
  máquinas del laboratorio de los miércoles. Los portátiles del equipo (Windows + Docker Desktop)
  sirven para desarrollar y ensayar el despliegue multi-máquina, y uno de ellos puede ser el
  generador de carga en el laboratorio. **Corregido por #22:** el generador de carga es un sexto
  ordenador del laboratorio, porque el portátil no llega al clúster.
- **Alternativa considerada:** hacerlo todo con los portátiles del equipo.
- **Por qué se descartó:** el enunciado liga la evidencia al laboratorio y al hardware asignado
  ("lab deployment", "deploy each design on the lab machines", "a laboratory demonstration using
  the assigned hardware"). Hacerlo solo con portátiles es un riesgo de nota evitable.
- **Sistema operativo en el laboratorio: Linux.** Las máquinas permiten elegir Windows o Linux al
  arrancar. Con Linux, Docker funciona directamente sobre el sistema, sin la máquina virtual (WSL2)
  de Docker Desktop: los puertos publicados se ven desde las otras máquinas sin capas intermedias, y
  esa máquina virtual no se mete en las medidas de CPU y memoria.
- **Consecuencia:** se ensaya en Windows (portátiles) y se mide en Linux (laboratorio). Por eso los
  scripts y las configuraciones de despliegue tienen que funcionar en los dos sitios, y la IP con la
  que cada servicio se anuncia se pasa por configuración, nunca se deduce del entorno.
- **Pendiente:** si Docker está instalado en el Linux del laboratorio y con qué permisos, y si las
  máquinas se ven entre sí por red (se comprueba el primer miércoles, `PLAN.md` Fase 0).
  Adelanto del 2026-11-17, en otro laboratorio: Docker se usa sin `sudo`, y una máquina llega al
  portátil por la wifi eduroam. **Resuelto el 2026-11-18** (`docs/cluster/inventory.md`): las
  cinco máquinas tienen Fedora 44 con Docker 29.6.2 y compose 5.3.1, se usan sin `sudo` y se ven
  entre sí. Llegan al portátil por eduroam, pero el portátil no llega a ellas.

## #7 — Corpus: lista fija con checksums y tres montones

- **Fecha:** 2026-11-14.
- **Decisión:** el corpus es una lista fija de IDs de Gutenberg guardada en el repo
  (`corpus/manifest.csv`) con el SHA-256 de cada libro, en tres montones:
  1. **Humo:** los 20 libros de la sesión oficial del Stage 2 (`11, 26, 43, 46, 74, 76, 84, 98,
     201, 521, 844, 1080, 1260, 1342, 1355, 1400, 1661, 17489, 1952, 2701`), con resultados de
     búsqueda esperados conocidos.
  2. **Base:** ~1.000 libros, el índice publicado sobre el que se miden las búsquedas.
  3. **Actualización:** ~200 libros distintos de la base, para medir ingesta, indexación e index
     freshness, y para tener trabajo en marcha durante las caídas provocadas.
- **Tamaños congelados (2026-11-14):** base 1.000 y actualización 200. Como el laboratorio se
  borra al reiniciar (#9), la base se carga cada miércoles, y el límite era que la carga no pasara
  de ~30 min. Medido con `scripts/measure_corpus_load.sh base` en el portátil de Tomás (28 hilos,
  pila de un solo host del Stage 2, 4 workers del Control Module, libros desde la copia local):
  1.000 de 1.000 libros indexados, 0 fallos, **5 min 52 s**, índice de 200 MB. El cuello de
  botella es indexar (1,33 s de media por libro, frente a 70 ms de ingesta). Es una medida
  orientativa en un portátil de desarrollo, no un resultado de benchmark: deja margen para
  máquinas del laboratorio hasta unas 5 veces más lentas. Con el formato de índice de #12 la
  misma carga baja a 1 min 25 s. **Revisar** el primer día que se cargue
  la base en el laboratorio: si allí pasa de ~30 min, se reduce la base (ver el último punto de
  "Cómo se eligen").
- **Por qué:** una lista fija con checksums cubre a la vez la reproducibilidad del dataset
  (enunciado §6.2) y el "contenido esperado" para comprobar la integridad tras las caídas (§5.3).
  Con los 300 libros del Stage 2 el índice es tan pequeño que copiarlo entero (Diseño A) o
  repartirlo (Diseño B) apenas cambia nada, y la comparación no enseñaría diferencias.
- **Alternativa considerada:** seguir con los 300 libros del Stage 2 que elegía
  `test/load/seed_corpus.sh` recorriendo IDs. Descartada porque esa selección depende de qué IDs
  sirve Gutenberg ese día; no es una lista fija.
- **Cómo se eligen (2026-11-14, aprobado por Tomás):**
  - Se parte del catálogo oficial `pg_catalog.csv` y se usan solo las filas de tipo `Text`.
  - Se quitan los del montón humo y se ordenan por el SHA-256 de `boogle-corpus:2026:<id>`.
  - Se recorren en ese orden y se descarta cualquier libro que no se pueda descargar o que no tenga
    las marcas START/END. Los primeros 1.000 válidos forman la base y los 200 siguientes la
    actualización.
  - La mezcla de idiomas y tamaños es la natural de Gutenberg: es lo realista.
  - El procedimiento completo y los comandos están en `corpus/README.md`. La herramienta es
    `cmd/corpus` (`select`, `fetch`, `verify`, `serve`), y `corpus/selection.json` guarda la
    fecha, la semilla y el SHA-256 del catálogo usado.
  - Si luego se reduce la base, se vuelve a lanzar `select` con el tamaño nuevo. La base nueva es
    un prefijo de la anterior, y la actualización pasa a ser los 200 libros siguientes.
- **Revisión del 2026-12-08 (decidido por Tomás): el corpus no crece, y A1 añade un análisis de
  escala.**
  - **El riesgo:** el profesor dijo que los benchmarks del Stage 1 se quedaban cortos, y pidió medir
    en un estado parecido al de producción. 1.220 libros son pocos frente a los ~70.000 de Gutenberg.
  - **Comparado con los stages anteriores:**
    - el Stage 1 usó 100 libros reales (61,4 MB) y llegó a "10.000" repitiendo esos 100, así que no
      crecía el vocabulario (`stage_1/report/sections/11_limitations.tex`);
    - el Stage 2 midió con unos 300 libros, y la reconstrucción con 383;
    - este tiene 1.220 libros reales y distintos (~485 MB) y 6,1 millones de fichas con la base.
  - **El límite de ~30 min ya no aprieta:** en el laboratorio la base carga en 72 s con el replica
    set (`results/lab-2026-12-07-design-a/`), así que el laboratorio cargaría unos 20.000 libros.
  - **Por qué no crece antes de la S3:**
    - descargar 10.000 libros más con la pausa de cortesía (#8, unos 9 s por libro) son unas 25 h;
    - habría que rehacer, sin ensayar, todo lo que depende del corpus: las respuestas esperadas
      (#23), las palabras de la sonda y las franjas de búsquedas (#28), el corte `lentement` del B
      (#3) y el paquete.
  - **Cómo se compensa:** con el análisis de escala de A1 en `PLAN.md`:
    - el tiempo de respuesta según la franja de frecuencia de cada búsqueda;
    - la memoria y el disco por libro de cada diseño, y la extrapolación a 10.000 y 70.000 libros;
    - el tamaño y sus motivos, dichos claramente en el informe.

## #8 — De dónde descargan los crawlers

- **Fecha:** 2026-11-14.
- **Decisión:**
  1. **Adquisición:** un script descarga cada libro del corpus de gutenberg.org **una sola vez**,
     despacio, y comprueba su checksum. Los libros no van en git (~0,5 GB); en el repo van la
     lista, los checksums y el script.
  2. **Copia local (mirror):** un servidor web sencillo sirve esos ficheros con la misma forma de
     URL que Gutenberg (`<base>/<id>/pg<id>.txt`). Vive en el portátil que genera la carga, al que
     nunca se le provocan caídas, y se declara como **infraestructura de soporte** y como
     dependencia que el clúster conserva (enunciado §2.3). **Corregido por #22:** vive en el sexto
     ordenador del laboratorio, que tampoco sufre caídas.
  3. **Los crawlers descargan igual que siempre** (HTTP, separar portada y texto, guardar en el
     almacén compartido); solo cambia la dirección, con la opción `-base-url` que ya tiene
     `cmd/ingestion` (hoy el rol de ingesta de `cmd/worker`, #13). Sin cambios de código.
  4. **Comparación A vs B:** siempre desde la copia local.
  5. **Ingesta real:** unas pocas ejecuciones aparte contra gutenberg.org con el montón de
     actualización, etiquetadas "fuente real", para informar del tiempo real de descarga.
- **Por qué:** el enunciado (§4.1) exige las mismas condiciones en las ejecuciones pareadas, y un
  servidor externo no las garantiza. El Stage 2 midió que la ingesta está limitada por la red
  (H14), así que descargando de Gutenberg se mediría a Gutenberg y a la pausa de cortesía, no al
  diseño. Además, Gutenberg puede bloquear la IP ante descargas automáticas masivas, y el
  laboratorio sale a internet con una sola IP. En el informe, la copia local se declara como
  diferencia controlada con el mundo real (§4.1 pide listar las diferencias inevitables), y las
  ejecuciones de "fuente real" cuantifican esa diferencia.
- **Alternativa considerada:** comparar los diseños descargando siempre de gutenberg.org, que es
  más realista. Descartada para la comparación por lo anterior; se conserva solo como medida aparte.
- **Corrección (2026-11-14, aprobada por Tomás): "gutenberg.org" pasa a ser el mirror oficial
  `gutenberg.pglaf.org`.**
  - **Por qué:** la política de robots de Gutenberg (`gutenberg.org/policy/robot_access.html`)
    reserva www.gutenberg.org a personas, avisa de que bloquea las IPs que descargan de forma
    automática y manda a los robots a sus mirrors. `gutenberg.pglaf.org` es uno de los mirrors que
    cita su guía de mirroring y sirve exactamente las mismas URLs (`/cache/epub/<id>/pg<id>.txt`).
  - **A qué afecta:** a la adquisición del punto 1, a las ejecuciones "fuente real" del punto 5 y al
    valor por defecto de `-base-url` del crawler (`crawler.DefaultBaseURL`), que ya apunta al
    mirror. De www.gutenberg.org solo se descarga una vez el catálogo, que la propia web publica
    para uso automático.
  - **Los ficheros cambian:** Gutenberg regenera los ficheros de `cache/epub` cada cierto tiempo,
    así que un libro descargado más tarde puede no coincidir con su checksum. La copia canónica es
    el **archivo del equipo**: la carpeta `corpus/mirror/` empaquetada con `tar` y guardada en el
    Drive del grupo. Los checksums sirven para demostrar que cualquier copia es idéntica a ese
    archivo. `corpus fetch` avisa de los libros que el mirror ya sirve distintos.
  - **Observado (orientativo, no es un resultado de benchmark):** desde la conexión de casa de
    Tomás, los 20 libros del montón humo (10,2 MB) tardaron unos 3 min desde este mirror, unos 9 s
    por libro con la pausa de 2 s incluida. La adquisición completa (~1.220 libros) lleva, por
    tanto, unas 2–3 h. Sirve solo para planificar. Las cifras del informe salen de las ejecuciones
    "fuente real" de la Fase 4, hechas con el montaje del laboratorio y con su run ID.
  - **La adquisición no es parte del benchmark:** solo prepara el dataset. Da igual qué ordenador
    descargue: los checksums garantizan que todos tienen los mismos bytes. Lo que sí entra en las
    mediciones es el ordenador que **sirve** la copia (`corpus serve`) durante las ejecuciones, que
    es el portátil generador de carga.
- **Cambio (2026-12-08, decidido por Tomás): no se hacen las ejecuciones "fuente real" del punto 5.**
  - **Por qué:**
    - el enunciado no las pide: §4.2 mide la ingesta como libros guardados por segundo, y eso ya
      sale de las ejecuciones pareadas contra la copia local;
    - no queda tiempo de laboratorio para ellas antes de la entrega del 2026-12-13;
    - no se ha comprobado que los ordenadores del laboratorio puedan descargar de
      `gutenberg.pglaf.org`.
  - **Qué cambia:**
    - la copia local se sigue declarando en el informe como diferencia controlada con el mundo real
      (§4.1), sin cuantificarla. El dato de la corrección de arriba (unos 9 s por libro desde casa
      de Tomás) se cita solo como orientativo;
    - el `-timeout` de 30 s de la ingesta (`crawler.DefaultRequestTimeout`) no cambia: solo se
      quedaba corto descargando de Internet.

## #9 — Las máquinas del laboratorio se borran al reiniciar

- **Fecha:** 2026-11-14.
- **Hecho:** todo lo guardado en un equipo del laboratorio se pierde al reiniciarlo.
- **Consecuencias, que son reglas:**
  1. **Cada miércoles el clúster empieza vacío:** sin imágenes de Docker, sin libros, sin índice,
     quizá sin Docker instalado. Hay que llegar con las imágenes ya construidas (en el portátil,
     #11) y con un script que levante cada diseño de una vez.
  2. **Cargar el corpus base es tiempo de laboratorio** y entra en el presupuesto de cada sesión
     (de ahí el límite de #7).
  3. **Los resultados se sacan al momento:** cada ejecución copia su carpeta `results/<run_id>/` al
     portátil o a GitHub al terminar. Lo que quede en una máquina del laboratorio se pierde al
     apagarla. Cómo se hace: #24.
  4. **Ningún dato que tenga que sobrevivir entre sesiones vive en el laboratorio:** ni la copia de
     los libros (va al portátil, #8), ni resultados, ni configuración que no esté en el repo.
  5. **Tipos de caída:** reiniciar una máquina equivale a sustituirla por una vacía, no a parar un
     proceso. Cada prueba de caos registra cuál de tres tipos fue: parada del proceso, desconexión
     de red, o reinicio (nodo vacío). El reinicio sirve además como evidencia de que un trabajador
     nuevo obtiene los datos que necesita sin copiarlos a mano (enunciado §2.3).
- **Cómo se llevan las imágenes al laboratorio:** decidido en #11.
- **Observado el 2026-11-18** (`docs/cluster/inventory.md`): `pc-1416`, apagada y encendida,
  conservó Docker y la carpeta `~/boogle`. Es una sola observación, en una máquina, y no se sabe
  si el borrado ocurre en otro momento (de noche, al cambiar de sistema, entre grupos). Por eso:
  - las reglas 1 a 4 siguen igual: se planifica como si cada miércoles empezara vacío, y que no
    lo esté solo ahorra tiempo (`fetch.sh` no vuelve a descargar lo que ya tiene);
  - la regla 5 cambia: **un reinicio no garantiza un nodo vacío**. Para la caída "nodo vacío"
    hay que vaciarlo a propósito (contenedores, volúmenes e imágenes) y registrarlo así;
  - se vuelve a comprobar en cada sesión y se anota en el inventario.
- **Observado el 2026-12-02** (`docs/cluster/inventory.md`,
  `results/lab-2026-12-02-smoke/README.md`): **las cinco máquinas conservaron el disco desde el
  2026-11-18**: imágenes, volúmenes y contenedores de Boogle. Docker volvió a arrancar esos
  contenedores al encender (`restart: unless-stopped`), con las imágenes viejas, y `pc-1427` seguía
  teniendo el datamart de aquel día. `pc-1415`, reiniciada al final de la sesión, conservó Docker,
  `~/boogle` y su volumen de Consul. Consecuencias:
  - **cada sesión empieza borrando los contenedores, volúmenes y redes `boogle-` de la anterior**,
    antes del primer `up`. Si no, se arranca con datos de otra sesión y las respuestas esperadas
    no cuadran. Se añade al procedimiento del `RUNBOOK.md` de la siguiente sesión;
  - la regla 5 queda confirmada: un reinicio no vacía el nodo, así que "nodo vacío" se hace a
    propósito;
  - las reglas 1 a 4 siguen: que el disco se conserve solo ahorra tiempo, nunca se cuenta con ello.
- **Otro motivo para limpiar (2026-12-02, ensayo en el portátil).** Un volumen de Consul de más de 7
  días hace que el servidor se niegue a arrancar (`refusing to rejoin cluster because server has
  been offline for more than the configured server_rejoin_age_max (168h0m0s)`). Así que sin la
  limpieza inicial, `pc-1427` tampoco arrancaría una semana después.

## #10 — Herramienta del corpus fuera de los servicios

- **Fecha:** 2026-11-14.
- **Decisión:** el corpus se gestiona con un binario aparte, `cmd/corpus`. Su lógica está en
  `internal/corpus` y la copia local en disco, con su servidor HTTP, en `internal/bookmirror`.
  Lista, checksums y registro de la selección viven en la carpeta `corpus/`. Se añaden al árbol
  orientativo de `CLAUDE.md` §4. El único cambio en un servicio es que el crawler expone
  `FetchText`, que descarga el texto tal cual, para no duplicar el cliente HTTP ni la
  clasificación de errores.
- **Por qué:** es infraestructura de soporte (enunciado §2.3), no uno de los tres oficios. Así
  ningún worker depende de ella, y la copia local corre en el portátil sin Docker.

## #11 — Las imágenes de Docker llegan al laboratorio en un paquete servido por la red local

*(Ampliada por #21: el paquete lleva también el código, va en un fichero por imagen y cada máquina
descarga solo las de su tipo.)*

- **Fecha:** 2026-11-14. **Aprobada por:** Tomás.
- **Decisión:** antes de cada sesión de laboratorio se hace un único paquete con `docker save` de
  **todas** las imágenes que usa el despliegue: las nuestras (los servicios) y las de terceros
  (mongo, nginx, garage, y las que se añadan, como Consul). El nombre del paquete lleva el commit
  del que salen nuestras imágenes. El portátil generador de carga lo sirve por HTTP en la red del
  laboratorio, igual que sirve los libros (#8), y cada nodo lo carga con `docker load`. El script
  que construye, sirve y carga el paquete se escribe cuando se prepare el primer despliegue en el
  laboratorio (Fase 1).
- **Hecho de partida:** las máquinas del laboratorio tienen internet por cable de red (Ethernet)
  a la red de la universidad (visto por Tomás, 2026-11-14). El repo `bigdata-devs/stage_3` es
  privado.
- **Alternativa considerada:** publicar las imágenes en GitHub Container Registry desde GitHub
  Actions y hacer `docker pull` en cada nodo. Descartada:
  - Al ser privado el repo, las imágenes también lo serían, y cada nodo tendría que hacer
    `docker login` con un token personal cada miércoles, porque las máquinas se borran (#9).
  - Las imágenes de terceros seguirían bajando de Docker Hub, que limita las descargas anónimas
    por IP pública, y todo el laboratorio sale por la misma IP.
- **Por qué:** no hay que escribir credenciales en máquinas compartidas, no dependemos de
  servicios externos ni de sus límites durante la sesión, y por la red local el reparto tarda
  segundos. Además, todos los nodos ejecutan exactamente las mismas imágenes, identificadas por el
  commit, lo que hace trazable cada ejecución.
- **Coste:** el paquete pesa del orden de 1 GB (estimación, sin medir) y hay que regenerarlo cada
  vez que cambia el código. Internet sirve solo de plan B, para instalar Docker si falta.
- **Depende de:** que las máquinas del laboratorio vean el portátil por la red, lo mismo que ya
  exige #8. Se comprueba el primer miércoles.

## #12 — Formato del índice: una ficha por (palabra, libro) y versiones con puntero

- **Fecha:** 2026-11-14. **Aprobada por:** Tomás. Concreta H6 y H7.
- **Decisión:**
  1. **Postings:** un documento por pareja `{term, book_id, tf}`, con índice único
     `{term, book_id}` (la búsqueda filtra por palabra y la unicidad hace idempotente reindexar) y
     otro `{book_id}` (para borrar las fichas viejas de un libro al reindexarlo).
  2. **Versiones:** cada versión del índice vive en sus propias colecciones, `books_v<n>` y
     `postings_v<n>`. Un documento en `index_versions` (`{_id: "current", current, building}`)
     dice cuál es la vigente. Cada petición lo lee una vez al empezar y lee esa versión entera.
     Publicar es una sola escritura en el puntero. Se guardan la vigente y la anterior, para
     que una búsqueda que leyó el puntero justo antes del cambio no se quede sin datos.
  3. **Libros que llegan durante una reconstrucción:** mientras dura, el puntero tiene
     `building: n+1`, y quien indexa escribe en las dos versiones. La reconstrucción marca
     `building` antes de listar el datalake (el núcleo lista en la primera llamada a `NextBook`),
     así que un libro o está en la lista o lo escribe su propia actualización. Vale entre
     réplicas, no solo dentro de un proceso.
- **Alternativas consideradas:**
  - Una sola colección con un campo `version`: descartada, porque al publicar habría que borrar
    millones de fichas viejas una a una, lo que es lento y carga la base de datos. Borrar una
    colección entera es instantáneo.
  - Índice `{term, tf: -1, book_id}`, que proponía el Stage 2 para leer el ranking en orden:
    solo sirve para consultas de una palabra; con varias palabras hay que agrupar por libro de
    todas formas, y el índice único sobre la pareja es lo que evita fichas duplicadas.
- **Medido (orientativo, no es benchmark):** `scripts/measure_corpus_load.sh base` en el mismo
  portátil y con la misma configuración que en #7. Formato del Stage 2: 5 min 52 s, 1,33 s de
  indexación por libro, 200 MB. Formato nuevo: **1 min 25 s, 0,27 s por libro (unas 5 veces
  menos), 351 MB**. El índice ocupa más porque cada ficha lleva su palabra y su libro, y es el
  precio esperado. Los 1.000 libros se indexaron sin fallos.
- **Consecuencia para el Diseño B:** si fuera MongoDB troceado, la clave de sharding tendría que
  ser por rangos de `term`, no hash, porque MongoDB no puede garantizar un índice único con una
  clave hash.
- **Pendiente, sin cambiar ahora:** el núcleo sigue guardando en memoria los libros que llegan
  durante una reconstrucción y los reindexa al final (Stage 2). Ya no hace falta, pero es
  inofensivo (reindexar es idempotente); se quita con la lista de tareas compartida (H8).

## #13 — Un solo programa trabajador; el oficio se elige con `-roles`

- **Fecha:** 2026-11-14. **Aprobada por:** Tomás. Cumple el enunciado §2.2 (trabajadores
  intercambiables, cambio de oficio por configuración y sin tocar código).
- **Decisión:**
  1. **Un binario, `cmd/worker`,** sustituye a `cmd/ingestion`, `cmd/indexing` y `cmd/search`, que
     se borran. Lleva dentro los tres oficios y arranca solo los que dice
     `-roles ingestion,indexing,search` (por defecto, los tres). Cambiar de oficio es reiniciar el
     mismo programa, o la misma imagen de Docker (`boogle-engine/worker`), con otro `-roles`.
  2. **Un servidor por trabajador** en `-addr` (por defecto `:7000`). Las rutas de un oficio que no
     tiene asignado responden `404`, igual que una ruta inexistente.
  3. **MongoDB solo si hace falta:** el trabajador se conecta al datamart si tiene el oficio de
     indexar o de buscar; uno que solo ingesta no abre conexión.
  4. **CORS solo en las rutas públicas de búsqueda** (`/search`, `/search/…`, `/books/…`): un
     trabajador con los tres oficios no abre a los navegadores las rutas internas de ingesta e
     indexación.
  5. **Swagger por oficio en `/swagger/<oficio>/`.** Los tres documentos viven en el mismo
     binario, así que se generan con `--instanceName <oficio>` (si no, chocan al registrarse); por
     eso los ficheros de `api/<oficio>/` pasan a llamarse `<oficio>_docs.go`,
     `<oficio>_swagger.json` y `<oficio>_swagger.yaml`. Se regeneran con
     `go generate ./cmd/worker`.
  6. **Identidad del nodo en cada línea de log:** `-node` (por defecto, el nombre de la máquina) y
     los oficios se añaden a todos los logs. Es la base de la matriz nodo × tarea (§2.2); el ID de
     tarea llega con la lista de tareas compartida.
  7. **El Control Module sigue aparte** (`cmd/control`): no es uno de los tres oficios del
     enunciado. El docker-compose de una sola máquina conserva los servicios `ingestion`,
     `indexing` y `search` en los puertos 7001, 7002 y 7003, ahora como la misma imagen con
     distinto `-roles`. El datalake sigue siendo una carpeta local hasta el almacén compartido.
- **Alternativas consideradas:**
  - **Cambiar el oficio en caliente** (una petición HTTP que activa o desactiva oficios sin
    reiniciar). Descartada: el enunciado pide cambiar de oficio "con la configuración", no en
    caliente, y añade estados intermedios (un oficio a medio apagar con peticiones en curso) que
    habría que probar sin que den nota.
  - **Mantener los tres programas como envoltorios finos** de un paquete común. Descartada: serían
    tres binarios y tres imágenes, y el informe tendría que defender que "es el mismo software"
    cuando a la vista no lo es. Un solo binario lo demuestra sin explicaciones.
- **Comprobado:** pruebas de `cmd/worker` (oficios, 404 de oficios no asignados, CORS solo en
  búsqueda, fallo al arrancar sin datamart) con MongoDB real, y la pila de docker-compose de punta
  a punta.

## #14 — Almacén compartido de libros: Garage (S3) con etiqueta de "completo"

- **Fecha:** 2026-11-14. **Aprobada por:** Tomás. Cumple el enunciado §2.1 (los libros completos
  llegan a indexadores de otras máquinas) y §2.3 (un trabajador nuevo obtiene los libros sin
  copiarlos a mano).
- **Hecho de partida:** MinIO, la herramienta que nombraba el plan, ya no se mantiene: dejó de
  publicar imágenes de Docker a finales de 2025 y su repositorio se archivó en 2026, con fallos de
  seguridad publicados sin arreglar (según blogs y noticias, no comprobado en el repositorio).
- **Decisión:**
  1. **Garage** (`dxflrs/garage:v2.5.0`, comprobada el 2026-11-14), que habla la API de S3.
     Guarda cada objeto entero en `replication_factor` máquinas y está pensado para clústeres de
     3 a 5 nodos. En una sola máquina va con 1 copia y `--single-node`, que crea el cubo y la clave
     al arrancar. En el laboratorio, varios nodos y 3 copias; el número exacto se fija al montar el
     despliegue de cada diseño.
  2. **Objetos de cada libro**, en este orden: `books/<id>/body.txt`, `books/<id>/header.txt` y, el
     último, la **etiqueta** `complete/<id>`, un JSON con el SHA-256 y el tamaño de cada parte. Un
     libro existe solo si tiene etiqueta; listar libros es listar `complete/`. En S3 cada objeto se
     escribe entero o no se escribe, así que nunca hay un libro a medias. Los SHA-256 sirven para
     las comprobaciones de integridad tras las caídas (§5.3).
  3. **Código:** un adaptador nuevo, `internal/objectstore`, que implementa los mismos puertos que
     el datalake en carpeta (`ingestion.BookStore`, `ingestion.DatalakeReader`,
     `indexing.BookSource`). Los puertos reciben `ctx`, porque ahora se lee por la red.
     `models.StoredBook` deja de hablar de carpetas y guarda una ubicación genérica; el campo `path`
     de `POST /ingest` no cambia. El datalake en carpeta se conserva para tests y scripts sin Docker:
     el trabajador usa el almacén si recibe `-object-store <url>`, y la carpeta si no.
  4. **Dependencia nueva:** `aws-sdk-go-v2` (cliente S3 oficial de AWS). Es el cliente S3 de Go más
     usado y mantenido, y funciona con cualquier servicio S3, así que cambiar Garage por otro no
     tocaría el código. Credenciales y dirección llegan por variables de entorno.
- **Alternativas consideradas:**
  - **GridFS en el MongoDB del datamart:** no añade piezas, pero libros e índice compartirían la
    misma base de datos (si cae, caen los dos) y ataría el almacén a la decisión del Diseño B (#3).
  - **SeaweedFS:** cumple, pero son varias piezas que montar (master, volúmenes y pasarela S3).
  - **Una carpeta compartida por red (NFS/SMB):** depende de una sola máquina y del sistema
    operativo, y Docker Desktop en Windows la complica.
- **Número de nodos y colocación:** se decide en #26 (2026-11-25), igual para los dos diseños.
- **Consecuencia para las caídas:** con 3 copias y el modo `consistent` (por defecto), Garage
  necesita 2 de las 3 máquinas que guardan un objeto para leerlo o escribirlo. Perder una no corta
  nada; perder dos de las tres sí, hasta que vuelvan. Hay que tenerlo en cuenta al declarar el
  límite de fallos de cada diseño (§5).
- **Comprobado (2026-11-14, portátil de Tomás):** tests del adaptador contra Garage real (libro sin
  etiqueta invisible, libro alterado rechazado, almacén caído como error y no como "no existe"), y
  el montón humo cargado por docker-compose con ingesta e indexación en contenedores distintos sin
  carpeta compartida: 20 de 20, reconstrucción leyendo del almacén, y los libros siguen tras
  recrear los contenedores.

## #15 — Una rama y un PR por subtarea

- **Fecha:** 2026-11-14. **Propuesta por:** Tomás, al darse cuenta de que todo iba a `main`.
- **Hecho de partida:** `CLAUDE.md` §6 ya pedía ramas y PR, pero desde la Fase 0 las subtareas se
  subieron directamente a `main` (hasta `f4e2d57`). No se reescribe esa historia: reescribir `main`
  rompería las copias que el equipo ya tenga y no aporta nada.
- **Decisión:**
  1. Cada subtarea se hace en una rama `<tipo>/<tema>` creada desde `main` actualizado, y entra en
     `main` por un PR con el resumen de la subtarea y cómo se comprobó.
  2. Se fusiona con **"Rebase and merge"** (o `git merge --ff-only` en local), **nunca con
     squash**, para que los commits lleguen a `main` con el mismo asunto. Así el protocolo de
     relevo de `PLAN.md` sigue funcionando: el último commit de `main` es el cierre de la última
     subtarea y lleva `PLAN.md`.
  3. Los `wip:` del relevo van a la rama, nunca a `main`. Quien retoma busca ramas sin fusionar
     (`git branch -r --no-merged origin/main`).
  4. Solo fusiona el Integrador, una vez verificada la subtarea. Laboratorio y Auditoría siguen
     pudiendo subir directamente a `main` sus commits que solo añaden (resultados, inventario,
     matriz, Inbox).
- **Por qué:** `main` queda siempre en un estado que funciona, que es lo que despliega
  Laboratorio; cada subtarea queda en un PR que Auditoría puede revisar al final de cada fase; y
  el historial de PRs sirve de evidencia para el informe y la defensa.
- **Alternativa considerada:** fusionar con squash, que deja un commit por subtarea en `main`.
  Descartada porque el asunto del commit fusionado sería el título del PR y no el que dice
  `PLAN.md`, y el protocolo de relevo dejaría de detectar desajustes.

## #16 — Lista de tareas compartida en MongoDB; el Control Module solo apunta y vigila

- **Fecha:** 2026-11-14. **Aprobada por:** Tomás. Concreta H8, H9 y H10. Cumple el enunciado §2.1
  (cómo reclaman trabajo los crawlers y evitan descargas duplicadas; qué actualizaciones tiene cada
  indexador y cómo se reintentan) y §2.3 (cómo se encuentra, reclama, completa y reanuda el trabajo;
  un indexador solo recibe un libro cuando está listo).
- **Decisión:**
  1. **La pizarra es la colección `tasks` del datamart.** Una tarea por paso y libro, con `_id`
     `ingest:<id>` o `index:<id>`, `state` (`pending`, `claimed`, `done`, `failed`), `owner` (el
     nodo), `token`, `attempts`, `lease_until`, `not_before`, `last_error` y las horas de reclamo
     y de fin. Apuntar una tarea que ya existe no hace nada.
  2. **Reclamar** es una sola operación atómica: "dame la tarea pendiente más antigua de este tipo,
     o una reclamada cuyo lease haya caducado, y ponla a mi nombre". Sube `token` y `attempts`. El
     lease dura 30 s y el trabajador lo renueva mientras trabaja. Todas las horas son las del
     servidor de MongoDB (`$$NOW`), nunca las del trabajador (H9).
  3. **Fencing token:** renovar, terminar o devolver una tarea exige el `token` con el que se
     reclamó. Un trabajador que pierde el lease (se colgó, perdió la red) ya no puede cambiar la
     tarea; su trabajo se descarta y lo repite quien la reclamó después. Como todas las escrituras
     son idempotentes, repetir trabajo no estropea datos.
  4. **Single-flight en todo el clúster:** como reclamar es atómico, cada libro lo descarga un solo
     trabajador a la vez, esté en la máquina que esté. El single-flight en memoria del Stage 2
     sigue dentro de cada proceso, para las peticiones HTTP manuales.
  5. **Cadena:** el trabajador de ingesta, al terminar, apunta `index:<id>`. Eso ocurre después de
     escribir la etiqueta `complete/<id>` en el almacén (#14), así que un indexador nunca recibe un
     libro incompleto.
  6. **Reintentos:** un error pasajero devuelve la tarea a `pending` con espera creciente
     (`not_before`); un error permanente (el libro no existe en Gutenberg, un libro que no
     coincide con su etiqueta) o agotar los intentos la deja en `failed` con su motivo.
  7. **Los trabajadores tiran de la pizarra:** cada oficio de ingesta o indexación arranca, además
     de su API, tantos bucles como huecos tenga (`-workers` y `-max-concurrent-updates`), que
     miran la pizarra cada medio segundo cuando no hay trabajo. Los tres oficios se conectan ahora
     a MongoDB (cambia el punto 3 de #13).
  8. **El Control Module solo apunta y vigila:** `-ids`, `-from/-to` y `-discover` apuntan tareas
     de ingesta y esperan a que cada libro termine (indexado o fallido), con el mismo resumen final
     de antes. `-retry-failed` devuelve las tareas fallidas a la pizarra y `-verify` compara las
     tareas de indexación hechas con lo que publica la búsqueda. Si se cae, no se pierde nada: la
     pizarra sigue y otro `control` puede seguir vigilando. Desaparecen su orquestador, su libreta
     en ficheros con `flock` (`internal/localstate`) y su cliente de la API de indexación.
  9. **Matriz nodo × tarea (§2.2):** cada tarea hecha conserva qué nodo la hizo, con qué `token` y
     cuándo, y cada línea de log de una tarea lleva `task_id` y `node`.
  10. **Limpieza de #12:** el núcleo de indexación deja de guardar en memoria los libros que llegan
      durante una reconstrucción para repetirlos al final; el datamart ya los escribe en las dos
      versiones.
- **Alternativas consideradas:**
  - **Consul KV** (que probablemente se añada para el descubrimiento): permite reclamar de forma
    atómica, pero no buscar "la tarea pendiente más antigua" con una consulta, y habría que
    montarlo antes de tiempo.
  - **Mantener la jefa repartiendo por HTTP** y solo compartir su libreta: la jefa seguiría siendo
    imprescindible (H10), y el enunciado pide que los trabajadores encuentren y reclamen trabajo.
- **Consecuencias:** MongoDB pasa a ser imprescindible también para coordinar (ya lo era para
  buscar); se resolverá con el replica set. Mirar la pizarra cada medio segundo añade hasta medio
  segundo de espera por paso, aceptable para nuestro volumen.
- **Visto en el laboratorio (2026-12-07, `lab-2026-12-07-fault-b`): un reintento vuelve a la cola
  detrás de las tareas más antiguas.** `Claim` coge la tarea de `not_before` más antiguo, y `Retry`
  le pone `not_before = ahora + espera`. Dos tareas que fallaron en la elección de `boogle-rs1` con
  `retry_in=2s` se reclamaron 17 s después, justo tras la última de las ~80 que esperaban desde
  antes. Es lo buscado (nadie se cuela), pero alarga la cola de una carga con fallos. Las tareas de
  la máquina caída se retomaron al vencer su lease, unos 30 s después de la caída.

---

## #17 — Sin rama `develop`; una etiqueta por despliegue en el laboratorio

- **Fecha:** 2026-11-14. **Aprobada por:** Tomás. Completa #15.
- **Decisión:**
  1. No hay rama `develop`: las ramas de subtarea salen de `main` y vuelven a `main` (#15).
  2. Antes de cada despliegue en el laboratorio, el Integrador crea en el commit de `main` que se
     va a desplegar una etiqueta anotada `lab-AAAA-MM-DD` (con `-2`, `-3`… si hay más de un
     despliegue ese día) y la sube: `git tag -a lab-2026-11-19 -m "lab deployment"` y
     `git push origin lab-2026-11-19`. Una etiqueta subida nunca se mueve ni se borra.
  3. Cada ejecución guardada en `results/<run_id>/` anota la etiqueta y el hash del commit
     desplegado (lo hará el arnés de benchmarks de la Fase 4), de modo que cada cifra del informe
     se puede llevar a la versión exacta del código que la produjo.
  4. **La entrega** (añadido el 2026-12-13, Javier, como en el Stage 2): el commit de `main` que
     respalda el informe entregado lleva la etiqueta anotada `v1.0.0` y una Release de GitHub,
     "Stage 3: Distributed Search Cluster", con las notas de la entrega y marcada como la última.
     Tampoco se mueve ni se borra; lo que se cambie después (para la defensa, por ejemplo) va en
     commits nuevos.
- **Por qué:** con un solo Integrador y una subtarea cada vez, `develop` añadiría un paso más sin
  evitar ningún conflicto, y obligaría al protocolo de relevo a mirar dos ramas. Lo que sí hace
  falta es saber qué versión se midió cada miércoles, y para eso basta una etiqueta.
- **Alternativa considerada:** *git-flow* con `develop` y `main` solo para versiones publicadas.
  Descartada por lo anterior.

---

## #18 — Descubrimiento con Consul y enrutado por readiness con consul-template y nginx

- **Fecha:** 2026-11-15. **Aprobada por:** Tomás. Cumple la herencia H11. Detalle en
  `docs/discovery.md`.
- **Decisión:**
  1. **Registro.** Cada trabajador apunta **cada uno de sus oficios** en el agente Consul de su
     máquina (API HTTP, sin librería nueva): servicio `boogle-<oficio>`, ID
     `boogle-<oficio>-<nodo>`, etiquetas `role:` y `node:`. Flags `-consul` (vacío = sin registro,
     como hasta ahora en local y en los tests) y `-advertise host:puerto`, obligatorio con
     `-consul`: en el laboratorio, **IP de la máquina en la LAN y puerto publicado**, nunca la del
     contenedor (`CLAUDE.md` §1). `-advertise :puerto` toma la primera IPv4 del proceso: solo vale
     dentro de un docker-compose de una máquina. El trabajador comprueba cada 10 s que sigue
     apuntado y se vuelve a apuntar si no; al apagarse se borra, espera 3 s y luego cierra.
  2. **Readiness por oficio.** `GET /health/live` (el proceso responde) y
     `GET /health/ready/{oficio}` (200 o 503 con el resultado de cada comprobación, en menos de
     800 ms). search: MongoDB responde **y** se leen el puntero de versión y un documento de las
     dos colecciones de la versión publicada. ingestion e indexing: MongoDB (la lista de tareas) y
     el almacén de libros. Consul la llama cada 2 s con 1 s de límite; una instancia nueva empieza
     en `critical` y una que lleva 1 min en `critical` se borra. El Diseño A cambiará solo la
     comprobación de search ("tengo cargada la versión requerida"; cómo, en #25).
  3. **Pasarela.** Imagen `boogle-engine/gateway` (`deploy/gateway`): nginx con consul-template
     0.43.1 como supervisor. consul-template escribe en el upstream las instancias de
     `boogle-search` que pasan la comprobación, anota en el log la lista nueva y recarga nginx con
     `SIGHUP`. Reintento en otra instancia si la conexión se rechaza o no se acepta en 1 s; 503
     `no_ready_instance` si no queda ninguna.
  4. **API pública.** La pasarela solo publica `/search`, `/search/*`, `/books/*` y, a propósito,
     `/swagger/search/*`; sin traducción de rutas. `/health/*`, `/ingest/*` e `/index/*` dan 404
     en la pasarela y solo se llaman en el puerto de cada trabajador.
  5. **IDs de petición.** La pasarela manda `X-Request-ID`; el trabajador lo devuelve con
     `X-Served-By: <nodo>` y escribe una línea `[HTTP] request` con el mismo ID.
  6. **Traza.** `scripts/trace_discovery.sh` hace entrar, caer (`docker kill`) y volver una
     instancia con búsquedas continuas y guarda en `results/<run_id>/` estados de Consul,
     lista efectiva de la pasarela, cada petición con su nodo e ID, y los milisegundos de cada
     cambio.
  7. Imágenes: `hashicorp/consul:2.0.4` y `hashicorp/consul-template:0.43.1`. En docker-compose,
     un agente `-dev` (UI y API en `127.0.0.1:8500`).
- **Por qué:** es la combinación de referencia del enunciado (§3.3); el fichero del upstream y las
  líneas de la pasarela son la "pertenencia efectiva al enrutado" que pide registrar; la readiness
  por oficio evita sacar de la búsqueda a un trabajador al que solo le falla el almacén de libros.
  Probado en docker-compose: entrada, caída y vuelta sin ninguna búsqueda fallida, con MongoDB
  parado las instancias de search salen solas y vuelven al arrancarlo.
- **Alternativas descartadas:**
  - **DNS de Consul resuelto por nginx** (`resolve`): una pieza menos, pero la lista efectiva no
    queda escrita en ningún sitio y la caché DNS añade retraso.
  - **Registro casero en MongoDB:** sin tecnología nueva, pero habría que reinventar las
    comprobaciones y se defiende peor.
  - **Swarm o Traefik:** necesitan red overlay entre máquinas, descartada en Windows (`CLAUDE.md`
    §1).
  - **DNS de Docker como hasta ahora:** solo funciona dentro de una máquina y no sabe nada de
    readiness.
- **Pendiente (resuelto en #20):** número de servidores Consul y en qué máquinas. Uno, en la
  máquina de infraestructura, fuera del plan de fallos.
- **Ampliación (2026-12-05, E4c): el gateway también reintenta un `503`.** En el ensayo del F1 del
  Diseño A, al restaurar `w1` fallaron unas 1000 búsquedas en 3 s con `500 no index snapshot loaded
  yet`. El agente de Consul reiniciado vuelve a unirse antes de su primera sincronización, y
  mientras tanto el catálogo conserva su comprobación de readiness en `passing`, de antes de la
  caída; consul-template lo devuelve al grupo de enrutado antes de que su instancia haya cargado un
  snapshot. Arreglo:
  - una instancia sin ninguna versión del índice cargada contesta `503 index_not_loaded` (con
    `Retry-After: 1`), no `500`;
  - nginx lo reintenta en otra instancia (`proxy_next_upstream error timeout http_503`), igual que
    ya hacía con una conexión rechazada.

  Un `500` sigue sin reintentarse, para no esconder fallos de verdad. El Diseño B no lo necesita:
  su instancia lee el índice de MongoDB y contesta bien desde el primer momento (0 fallos en su F1).
  Comprobado con un F1 corto del A: `w1` rechazó 4 búsquedas con `503` al volver, el gateway las
  repitió en otra instancia y ninguna llegó al cliente como fallo. Detalle en `docs/discovery.md`.
- **Visto en el laboratorio (2026-12-07, S1 y S2): cuánto tarda una instancia en salir del grupo.**
  - **Muere solo la trabajadora:** su comprobación falla en la siguiente vuelta, así que sale
    entre 0 y unos 2 s después (`CheckInterval`). Medido: 0,55 s en `discovery-a` y 2,0 s en
    `discovery-b`; la diferencia es el momento del ciclo, no el diseño.
  - **Muere también su agente de Consul** (lo que hace `fault.sh kill`): nadie ejecuta la
    comprobación, y el servidor la da por caída por el *gossip*, a los ~5 s (`fault-a` y `fault-b`).
  - En los dos casos, la pasarela reintentó en otra instancia las peticiones que le llegaron
    mientras tanto (1 en `discovery-a`, 3 en `discovery-b`, `fault-a` y `fault-b`), y ninguna
    falló.
  - **Al volver, el `passing` de antes de la caída reaparece un instante** (la ampliación de
    arriba): en `fault-b`, `pc-1415` entró y salió del grupo en el mismo segundo, antes de que su
    trabajadora escuchara. La conexión rechazada se reintentó en otra instancia. Queda cubierto por
    el reintento de la pasarela; no se cambia.

---

## #19 — Los IDs de tarea y de petición viajan en el `context` hasta cada línea de log

- **Fecha:** 2026-11-15. **Aprobada por:** Tomás. Cumple la trazabilidad de punta a punta de
  `CLAUDE.md` §3.2.
- **Decisión:**
  1. Paquete `internal/logctx`: `logctx.With(ctx, clave, valor, ...)` cuelga atributos de log del
     `context`, y `logctx.Handler`, instalado una vez en `cmd/worker` y `cmd/control`, los escribe
     primero en cada línea hecha con `slog.InfoContext`/`WarnContext`/`ErrorContext`. Si la línea
     ya trae la misma clave, gana la de la línea.
  2. El runner de tareas cuelga `task_id`, `book_id`, `token` y `attempt` del `context` que pasa al
     manejador; el middleware HTTP del trabajador cuelga `request_id`. `node` y `roles` siguen en
     el logger por defecto.
  3. Todo log de los núcleos, adaptadores y manejadores con un `ctx` a mano usa la variante
     `*Context`. Regla nueva en `CLAUDE.md` §3.2: un `slog.Info` sin `ctx` pierde los IDs.
  4. El trabajo que sigue aunque el que lo pidió se vaya (la descarga compartida de ingestion)
     corre sobre `context.WithoutCancel(ctx)` del primero que la pidió: conserva sus IDs, no su
     cancelación. Nunca `context.Background()`.
  5. Las líneas de arranque, parada y registro no pertenecen a ninguna tarea: solo llevan `node` y
     `roles`.
- **Por qué:** los puertos no cambian (ninguno recibe un logger), el código que está lejos del
  runner etiqueta sus líneas solo con usar el `ctx` que ya recibe, y un libro o una petición se
  siguen entre máquinas con `grep`. Probado en docker-compose: `grep "book_id=11 "` da la tarea
  `ingest:11` (reclamada, guardada, hecha) en un nodo y `index:11` en otro, y el `request_id` de la
  búsqueda que la devuelve aparece en la línea de la pasarela y en la de la instancia que la sirvió.
- **Alternativas descartadas:**
  - **Pasar un `*slog.Logger` por los puertos:** cambia todas las firmas de los núcleos y obliga a
    cada adaptador a recibirlo.
  - **Poner el ID a mano en cada línea:** se olvida en la siguiente línea que alguien añada.
  - **Trazas distribuidas (OpenTelemetry):** pide un colector y un visor más en el clúster para lo
    que aquí resuelve `grep`.

## #20 — Despliegue en varias máquinas: una máquina de infraestructura y el resto trabajadoras

- **Fecha:** 2026-11-16. **Aprobada por:** Tomás. Resuelve el pendiente de #18. Comandos en
  `RUNBOOK.md`.
- **Decisión:**
  1. **Dos tipos de máquina.** Una sola máquina `infra` lleva la infraestructura de soporte:
     MongoDB, Garage, el servidor Consul y la pasarela (`deploy/compose.infra.yml`). Todas las
     demás son `worker`: un agente cliente de Consul y un `cmd/worker` con los oficios que diga su
     configuración (`deploy/compose.worker.yml`). El portátil generador de carga (espejo de libros,
     paquete de imágenes, k6) no entra en el clúster.
  2. **La máquina `infra` queda fuera del plan de fallos.** Las pruebas de caos de la Fase 4
     tumban máquinas `worker`; el informe dice qué piezas de soporte quedaron fuera y por qué.
  3. **Un solo servidor Consul**, en la máquina `infra` (`-server -bootstrap-expect 1`), y un
     agente cliente por máquina trabajadora con `-retry-join` al servidor. Todos se anuncian con la
     IP de la LAN y publican el puerto de gossip 8301 (tcp y udp); el servidor publica además 8300.
     La API HTTP (8500) y `/routing` de la pasarela quedan en el loopback de cada máquina.
  4. **Un fichero de clúster** (`deploy/cluster/*.hosts`): una línea por máquina con nombre, IP de
     la LAN, tipo y oficios, más ajustes del clúster en líneas `CLAVE=valor` (`MIRROR_URL`). Es
     también la tabla máquina × oficio: cambiar el oficio de una máquina es editar su línea y
     volver a arrancarla, sin tocar código (enunciado §2.2). El `lab.hosts` de cada sesión de
     laboratorio se sube con su etiqueta `lab-AAAA-MM-DD` (#17); los de ensayo personales
     (`laptops.hosts`, `single-host.hosts`) no se suben.
  5. **Un solo script por máquina**, igual en Git Bash y en Linux:
     `scripts/node.sh up|down|status|env|control <máquina> [fichero]`. Lee la línea de su máquina,
     elige el compose de su tipo y le pasa la IP, los oficios y la IP de `infra`; `up` espera a que
     todo esté sano. `scripts/net_check.sh` prueba desde cada máquina los puertos TCP de todas las
     demás (abierto; rechazado = la red llega; sin respuesta = IP, cortafuegos o red que aísla).
  6. **Un trabajador por máquina, en el puerto 7000**, con los tres oficios por defecto. Las
     opciones `port=` y `serf=` de una línea solo sirven para ensayar varias "máquinas" en un mismo
     ordenador (`deploy/cluster/single-host.example.hosts`), que nunca cuenta como hosts físicos
     distintos.
- **Por qué:** MongoDB y Garage son todavía instancias únicas (`docs/coordination.md`); si vivieran
  en una máquina que se apaga, cada prueba de caos tumbaría el sistema entero y no mediría a los
  trabajadores. Con el único servidor Consul en una máquina que no se apaga basta uno; con 3 o 5 en
  máquinas trabajadoras, tumbar 2 o 3 deja a Consul sin mayoría y el listín se congela. Un fichero
  y un script iguales en todas las máquinas evitan configurar cada una a mano cada miércoles (#9).
  Ensayado en un portátil con la IP de la LAN (infra y dos trabajadores): los tres agentes `alive`,
  dos libros ingeridos e indexados por el clúster, búsquedas por la pasarela repartidas entre los
  dos trabajadores, y al parar uno sale del enrutado sin ninguna búsqueda fallida.
- **Alternativas descartadas:**
  - **Repartir la infraestructura entre las máquinas trabajadoras:** más realista, pero una caída
    de esa máquina mezcla el fallo del trabajador con el del estado; replicar el estado es trabajo
    de los diseños (Fases 2-3).
  - **3 o 5 servidores Consul:** solo hacen falta si la máquina de infraestructura entra en el plan
    de fallos.
  - **Un compose por máquina escrito a mano:** cinco ficheros casi iguales que hay que mantener a la
    vez.
- **Corregida por #26 (2026-11-25):** MongoDB y Garage dejan de vivir solo en la máquina `infra`:
  los libros y la lista de tareas se replican en varias máquinas, en los dos diseños. Lo demás de
  esta decisión sigue igual mientras #26 no concrete la colocación.
- **Pendiente:** ensayarlo en 2-3 portátiles (y antes, comprobar que se ven entre sí) y después en
  el laboratorio, donde se decide qué máquina es `infra`.

## #21 — El paquete del laboratorio lleva el código y las imágenes, una por fichero

- **Fecha:** 2026-11-16. **Aprobada por:** Tomás. Amplía #11. Comandos en `RUNBOOK.md`.
- **Decisión:**
  1. **Qué lleva.** `scripts/bundle.sh build <ref>` crea `dist/<ref>/` en el portátil generador de
     carga:
     - `source.tar.gz`: el repo de ese ref, hecho con `git archive`;
     - un `images/<nombre>.tar.gz` por imagen, para `linux/amd64`;
     - `fetch.sh`;
     - `manifest.txt`: el commit y, por cada fichero, los tipos de máquina que lo necesitan y su
       SHA-256.

     Nuestras imágenes se construyen desde el código archivado, nunca desde la carpeta de trabajo,
     así que el paquete es exactamente lo que dice la etiqueta. `dist/` no se sube al repo.
  2. **Cómo llega.** `scripts/bundle.sh serve <ref>` lo sirve con un nginx en Docker en el puerto
     8090. En cada máquina del laboratorio se descarga `fetch.sh` con `curl` y se ejecuta
     `bash fetch.sh <URL o carpeta> <none|infra|worker>`. Ese comando hace cuatro cosas:
     - comprueba cada fichero contra el manifiesto;
     - descomprime el repo en `~/boogle`;
     - copia `lab.hosts` si el paquete lo trae;
     - carga solo las imágenes de su tipo.

     Volver a ejecutarlo solo trae lo que cambió. Con `none` solo se descomprime el código.
  3. **Plan B.** La misma carpeta en un USB: `fetch.sh` acepta una carpeta en lugar de una URL.
  4. **`lab.hosts` se publica aparte.** Las IPs se conocen el mismo miércoles: se escribe en el
     portátil, `scripts/bundle.sh hosts <ref>` lo copia al paquete servido, y cada máquina vuelve a
     ejecutar `fetch.sh`.
  5. **Inventario.** `scripts/lab_inventory.sh` funciona sin Docker. Comprueba el nombre, las IPs,
     la CPU, los núcleos, la RAM, el disco, la arquitectura y el sistema, y si existen `docker` y
     `docker compose` y se pueden usar sin `sudo`. Imprime una fila para `docs/cluster/inventory.md`
     (plantilla nueva, la mantiene Laboratorio).
- **Por qué:**
  - Las máquinas del laboratorio llegan vacías y el repo es privado. Sin el código no hay
    `node.sh` ni compose, y no queremos credenciales de GitHub en máquinas compartidas (#11).
  - Un fichero por imagen evita mandar MongoDB a todas las máquinas: una trabajadora descarga unos
    105 MB y la infra unos 450 MB, de un paquete de 447 MB comprimido (medido con `main` el
    2026-11-16).
  - Probado:
    - construcción en 36 s;
    - descarga desde un contenedor Linux por la red (trabajadora en 15 s; repetirla, 0,1 s);
    - desde una carpeta como si fuera un USB;
    - en una máquina sin Docker accesible, el código se descomprime y sale con estado 3;
    - el inventario funciona en Linux y en Git Bash.
- **Alternativas descartadas:**
  - **Un único `docker save` con todas las imágenes:** cada máquina descargaría los 1,2 GB de
    MongoDB sin comprimir aunque no los use.
  - **Clonar el repo en cada máquina:** pide credenciales cada miércoles (#9, #11).
  - **Servir con `cmd/corpus serve`:** mezclaría la herramienta del corpus con el despliegue;
    nginx ya está en el portátil, porque es la base de la pasarela.
- **Pendiente:** cómo sacar del laboratorio los resultados y los logs de cada máquina (#9, regla
  3). Las máquinas no pueden subir a GitHub. Se resuelve antes de la Fase 4. El 2026-11-18 se
  hizo a mano: cada máquina subió sus ficheros con `curl -T` a un receptor HTTP provisional en el
  portátil. Hacerlo al revés no es posible, porque el portátil no puede abrir conexiones hacia
  el laboratorio. Falta convertirlo en un script del repo. **Resuelto en #24** (2026-11-18):
  `scripts/collect.sh`.
- **Observado el 2026-11-18, en el portátil de Javier** (Docker Desktop 29.9.3, almacén de imágenes
  containerd):
  - `bundle.sh build` se paraba al guardar `hashicorp/consul:2.0.4` con *does not provide the
    specified platform (linux/amd64)*;
  - la copia local estaba incompleta: servía para arrancar contenedores, pero le faltaban las capas
    descargadas, que son lo que exporta `docker save`;
  - `docker pull` la daba por actualizada, y `docker save` sin `--platform` dejaba un fichero de
    1,4 KB sin capas, que `docker load` aceptaba sin error;
  - se arregló borrando la imagen (`docker image rm`): la descarga nueva salió completa y el paquete
    se construyó entero (447 MB);
  - no se sabe cómo llegó incompleta, porque ya estaba en ese Docker antes del primer `build`.

  **Decisión:** solo se documenta, en `RUNBOOK.md` ("The lab bundle"). Que `bundle.sh` borre y
  vuelva a descargar la imagen por su cuenta se descartó: podría tocar imágenes que estén usando
  contenedores del ensayo, y solo se ha visto una vez.

## #22 — El generador de carga es un sexto ordenador del laboratorio

- **Fecha:** 2026-11-18. **Decidida por:** Tomás (grupo). Corrige #6 en lo que toca al generador de
  carga.
- **Decisión:** el generador de carga (k6) y los scripts que provocan las caídas corren en un
  **sexto ordenador del laboratorio**. Sigue estas reglas:
  - no ejecuta ningún servicio del clúster;
  - nunca se le provoca una caída;
  - en el fichero de clúster aparece como máquina aparte.

  El portátil sigue sirviendo el paquete (#21), y el resto del laboratorio le envía los
  resultados.
- **Por qué:**
  - El 2026-11-18 se vio que el portátil, en eduroam, no puede abrir conexiones hacia el
    laboratorio (`docs/cluster/inventory.md`). Por eso no llegaría a la pasarela.
  - Un ordenador del laboratorio está en la misma red cableada que el clúster y no comparte
    máquina con los servicios que mide, como pide la herencia H13.
- **Alternativas descartadas:**
  - **El portátil por cable:** no se sabe si hay tomas ni si la red lo admite. Además, mediría
    desde un hardware distinto cada vez.
  - **Un router propio:** cambiaría la red del laboratorio, que es la que pide el enunciado.
- **Ampliación (2026-11-18, aprobada por Tomás): el espejo de libros (#8) también va en este
  ordenador.**
  - **Por qué:** desde el portátil, los libros viajan por la wifi eduroam, compartida y más lenta
    que el cable. En un benchmark de ingesta se mediría esa wifi y no a los trabajadores. Desde el
    sexto ordenador viajan por la red cableada del laboratorio.
  - **¿Será un cuello de botella?** Se espera que no. Servir ficheros es barato: la base entera son
    unos 400 MB y la carga más rápida medida (1 min 25 s, #12) pide unos 40 Mbit/s de media, muy
    por debajo de una red cableada. k6 y el espejo casi no coinciden, porque los benchmarks de
    ingesta y los de búsqueda se miden por separado.
  - **Se mide, no se supone:** el uso de CPU y de red de este ordenador entra en los recursos por
    nodo de cada ejecución (enunciado §4.2). Si se acerca a su límite, se ve en los datos.
  - **Mientras no esté hecho:** el portátil sigue sirviendo el espejo, y sirve para las sesiones
    que no miden ingesta.
- **Pendiente:**
  - qué ordenador es, cada sesión, en el inventario, con la velocidad de su enlace de red;
  - ~~cómo se sirven los libros allí sin Go~~: PR 3a, abajo;
  - ~~cómo llegan los libros a ese ordenador cada sesión~~: PR 3b, abajo.
- **Implementación, PR 3a de E3 (2026-12-04): el tipo de máquina `loadgen`.** Propuesta aprobada
  por Tomás el 2026-12-04. E3 va en dos PR: 3a (esto) y 3b (el paquete le lleva los libros y las
  imágenes).
  - **En el fichero de clúster**, una línea `<nombre> <ip> loadgen -`, como mucho una. Sin roles ni
    `data`/`rs1`: `node.sh` lo rechaza. `mirror=N` cambia el puerto del espejo (8080 si no).
  - **El espejo sale solo de esa línea:** si el fichero no pone `MIRROR_URL`, los crawlers
    descargan de `http://<ip del loadgen>:8080`. Cuando el sexto ordenador esté en `lab.hosts`, se
    quita su `MIRROR_URL`, que hoy apunta al portátil.
  - **`deploy/compose.loadgen.yml`**, lo que arranca `node.sh up` en esa máquina:
    - el espejo, `cmd/corpus serve` en una imagen nueva, `boogle-engine/corpus`, del mismo
      Dockerfile (`SERVICE=corpus`). Sirve `corpus/mirror` igual que en el portátil, `/healthz`
      incluido, y sin Go en el ordenador;
    - un agente cliente de Consul, para que `control` encuentre las instancias de búsqueda;
    - el `sampler`, para ver en los datos que el generador no fue el cuello de botella;
    - `control` (perfil `tools`). Llega a la pasarela y a Garage por la IP de la máquina de
      infraestructura. En el B, `deploy/design-b/compose.loadgen.yml` le pone su propio `mongos`.
  - **Los demás scripts:**
    - `node.sh control` funciona en esa máquina, así que `block.sh` lanza los bloques desde ella
      sin cambios;
    - `collect.sh send` se lleva también de ella las salidas de `control`;
    - `fault.sh kill` se niega a tumbar la máquina con el espejo, antes de escribir nada;
    - `net_check.sh` prueba en ella el puerto del espejo y el de Consul.
  - **Probado en el portátil:**
    - `node.sh env` en los dos diseños: el espejo sale de la línea, `mirror=` lo cambia, un
      `MIRROR_URL` explícito gana, y se rechazan dos `loadgen`, uno con roles y uno con `data`;
    - `docker compose config` del `loadgen` en A y en B;
    - el espejo en contenedor, en un proyecto de prueba aparte: `/healthz` da 200, los 1.220 libros
      coinciden con el SHA-256 de `corpus/manifest.csv` por HTTP, y una carpeta da 404;
    - `fault.sh kill` contra él: se niega y no deja fichero.
  - **Sin probar hasta el ensayo de E4:** `node.sh up` entero, con el agente de Consul uniéndose a
    un servidor y `control` lanzado desde esta máquina. En el portátil no hay servidor de Consul en
    la red al que unirse.
- **Implementación, PR 3b de E3 (2026-12-05): el paquete equipa al `loadgen`.** Con él, E3 queda
  hecha.
  - **`bundle.sh build`:**
    - comprueba primero el espejo del portátil contra el `corpus/manifest.csv` de la referencia,
      con `corpus verify` en la imagen `corpus`, así que no hace falta Go. Si falta o difiere un
      libro, no construye;
    - lo empaqueta en `mirror.tar.gz` (unos 180 MB, de 485 MB de libros), con su línea `mirror` y
      su SHA-256 en `manifest.txt`;
    - añade la imagen `corpus` y `grafana/k6:2.4.0`, y marca para `loadgen` las de `control`,
      `consul`, `sampler` y `mongo:7` (esta, para el `mongos` del B).
  - **`fetch.sh … loadgen`** carga solo esas seis imágenes y descomprime los libros en
    `corpus/mirror`. Como con las imágenes, guarda una marca por SHA-256 y no repite nada al
    volver a ejecutarlo. Las demás máquinas no descargan ni los libros ni k6.
  - **Lo que descarga el `loadgen`:** unos 680 MB, de los que 300 son `mongo:7`, que solo usa el
    B. El paquete entero pasa de unos 500 MB a 718 MB.
  - **Probado en el portátil:**
    - un paquete de `main` construido en 1 min 45 s: el espejo pasó la comprobación (1.220
      libros);
    - instalado con `fetch.sh` desde la carpeta (como con el USB) en una carpeta temporal, como
      `loadgen`: cargó las seis imágenes y no las del trabajador, la pasarela ni Garage, en 57 s;
    - los libros descomprimidos pasan `corpus verify`, y el espejo levantado desde esa carpeta sirve
      un libro con su SHA-256;
    - una segunda ejecución no descarga nada, `worker` no recibe los libros, y `loadgen,data` se
      rechaza;
    - después se borraron el paquete de prueba y las carpetas.

---

## #23 — Resultados esperados: un oráculo fuera de MongoDB y una comprobación por la pasarela

- **Fecha:** 2026-11-18. **Decidida por:** Tomás (diseño aprobado en el chat).
- **Decisión:** las respuestas esperadas de un conjunto fijo de consultas se calculan **sin el
  clúster**, directamente desde los libros del espejo, y una comprobación las compara con lo que
  devuelve la pasarela.
  - **Consultas:** `corpus/queries.txt`, 29 consultas fijas. Incluyen palabras raras y comunes,
    varias palabras (AND), mayúsculas y signos, palabras repetidas, palabras vacías y números
    romanos, y consultas sin resultados.
  - **Oráculo** (`internal/oracle`): un índice invertido en memoria. Lee cada libro del espejo,
    comprueba su SHA-256 contra el manifiesto, lo separa con `crawler.SplitBookText` y lo trocea
    con `indexer.ProcessText`, el mismo tokenizer del sistema (herencia H2). Para cada consulta:
    - las palabras pasan por la misma normalización que la búsqueda: sin palabras vacías ni números
      romanos, sin repetidas, como mucho 10;
    - un libro sale solo si tiene **todas** las palabras (AND);
    - orden: suma de frecuencias de mayor a menor y, si empatan, ID de libro de menor a mayor.
  - **Fichero de resultados esperados:** `go run ./cmd/corpus expect -set smoke` escribe
    `corpus/expected/smoke.json` con el total y los IDs ordenados de cada consulta (límite 20, el
    de la API). `base.json` es lo mismo para el montón base. Los dos están en el repo y en las
    imágenes (`/usr/share/boogle/expected`), así que en el laboratorio no hace falta Go.
  - **Comprobación:** `control -check-queries <fichero>` manda cada consulta a la pasarela y compara
    el total y la lista ordenada de IDs. Cada consulta deja una línea de log con `request_id` y
    `served_by`, así que se sabe qué trabajador dio cada respuesta. Si alguna difiere, termina con
    estado 1.
- **Por qué:**
  - El enunciado pide en el repo los resultados esperados de las consultas (§6.2), que las
    búsquedas devuelvan lo esperado aunque los datos estén en otro nodo (§2.1) y comprobar la
    equivalencia de los dos diseños sobre el mismo estado del índice antes de comparar velocidad
    (§4.1).
  - Si las respuestas esperadas salieran de MongoDB, un fallo del datamart quedaría copiado en el
    fichero y nunca se vería. El oráculo comparte con el sistema solo el tokenizer, que H2 obliga a
    compartir, y la regla de orden, que es parte del contrato de la API.
  - Sirve igual para el Diseño A y el Diseño B: los dos se comparan contra el mismo fichero.
- **Cuándo se ejecuta:** fuera de las ventanas de medida. Tras cargar un montón y antes de medir
  (equivalencia, §4.1), y tras una caída para la integridad (§5.3). k6 solo mide; no comprueba
  contenidos.
- **Alternativas descartadas:**
  - **Guardar a mano lo que devolvió el sistema un día:** confirmaría los errores que ya tuviera.
  - **Comparar solo los totales:** no detecta un orden equivocado ni un libro cambiado por otro.
- **Probado (2026-11-18):** en el ensayo en un solo ordenador (infra, w1 y w2), con el montón humo
  cargado, `smoke.json` da 29 de 29 iguales; con `base.json` sobre ese mismo índice, 26 consultas
  difieren y termina con estado 1, como debe.
- **Si cambia:** `corpus/queries.txt`, el tokenizer, la regla de orden o el manifiesto obligan a
  regenerar `corpus/expected/` en el mismo commit.

---

## #24 — Los resultados salen del laboratorio subidos al servidor del paquete

- **Fecha:** 2026-11-18. **Decidida por:** Javier (Integrador), en el chat. Resuelve el pendiente
  de #21 y la regla 3 de #9.
- **Decisión:**
  1. **Receptor.** El mismo nginx que sirve el paquete (`scripts/bundle.sh serve`, puerto 8090)
     acepta `PUT` en `/upload/<run_id>/<máquina>/<fichero>` con el módulo WebDAV de la imagen
     oficial (`deploy/bundle/default.conf`). Solo `PUT`: lo subido no se puede listar, descargar
     ni borrar, y no se puede pisar el paquete. Se guarda en `dist/incoming/`, fuera de git.
  2. **Envío.** `scripts/collect.sh send <run_id> <máquina>` se ejecuta en cada máquina al terminar
     cada ejecución, antes de `node.sh down`, que borra los contenedores y sus logs. Reúne en
     `dist/outbox/<run_id>/<máquina>/`:
     - los `docker logs` de sus contenedores;
     - `status.txt` (`node.sh status`) y `collect.txt` (ejecución, máquina, etiqueta y commit del
       paquete, #17);
     - los ficheros que otros scripts dejaron en su `results/<run_id>/`, como la traza de
       descubrimiento;
     - en la máquina `infra`, las salidas del control guardadas desde el último envío;
     - `SHA256SUMS`, con la suma de cada fichero.

     Luego lo sube todo con `curl -T`, `SHA256SUMS` el último, a `RESULTS_URL`: una línea del
     fichero de clúster, como `MIRROR_URL`. La copia local se queda: si falla la subida, se repite
     `send` o se lleva la carpeta en un USB.
  3. **Salida del control.** `node.sh control` la guarda además en
     `dist/control/control-<hora UTC>.txt`, con el comando en la primera línea, y conserva su
     estado de salida (el 1 de `-check-queries` cuando una consulta difiere).
  4. **Aceptar.** En el portátil, `scripts/collect.sh accept <run_id>` comprueba cada carpeta de
     máquina contra su `SHA256SUMS`, sin ficheros de más ni de menos, y la mueve a
     `results/<run_id>/<máquina>/`. Si alguna falla, o ya existe en `results/`, no mueve ninguna:
     una carpeta de ejecución nunca se pisa. `SHA256SUMS` se commitea con la carpeta, como registro
     de integridad.
- **Por qué:**
  - El portátil no puede abrir conexiones hacia el laboratorio (#21, #22), así que tienen que
    enviar las máquinas. Y en ellas no hay credenciales de GitHub (#11).
  - Al reutilizar el servidor del paquete no hace falta ni puerto, ni regla de cortafuegos, ni
    contenedor nuevos. Además, las máquinas ya llegan a él, porque de ahí bajan el paquete.
  - La parada en `incoming/` evita que una subida repetida, con el `run_id` de otra ejecución o de
    cualquiera en la misma red, pise evidencia ya guardada. Las sumas demuestran que lo guardado es
    lo que salió de cada máquina.
- **Alternativas descartadas:**
  - **Un receptor en Go** (`cmd/corpus receive` o un binario nuevo): más código que mantener, y
    mezclaría la herramienta del corpus con el despliegue, como ya se descartó en #21.
  - **Un receptor aparte en otro puerto:** otra regla de cortafuegos y otro contenedor para lo
    mismo.
  - **Subir directamente a `results/`:** más simple, pero una subida repetida o con un `run_id`
    equivocado pisaría ficheros ya commiteados.
  - **scp o rsync desde las máquinas:** pide un servidor SSH en el portátil Windows y credenciales
    en máquinas compartidas.
- **Riesgo aceptado:** mientras se sirve el paquete, cualquiera en la misma red puede subir ficheros
  a `dist/incoming/`, de hasta 512 MB cada uno. No puede leer ni borrar nada, `accept` rechaza lo
  que no cuadre con las sumas y el servidor se para al terminar (`bundle.sh stop`).
- **Comprobado (2026-11-18):**
  - **Sin Docker,** con la misma configuración en nginx 1.24, trabajadores sin privilegios y un
    `docker` simulado. `accept` rechaza un fichero alterado, un fichero de más, una máquina sin
    `SHA256SUMS` (sin mover las otras) y una carpeta que ya existe. El servidor rechaza GET,
    DELETE, MKCOL y PROPFIND en `/upload/`, y PUT fuera de `/upload/`.
  - **Ensayo en el portátil de Javier** (Windows, Git Bash, Docker Desktop; infra, `w1` y `w2` de
    `single-host.hosts`):
    - dos ejecuciones del control guardadas, la segunda con estado 1;
    - envío desde las tres máquinas y `accept` con las sumas correctas (8, 4 y 4 ficheros);
    - 403 al intentar descargar lo subido.
  - **El ensayo encontró un fallo que solo pasa en Windows, ya corregido:** con la conversión de
    rutas de Git Bash desactivada, el `curl` y el `git` de Windows no abrían las rutas `/c/...`.
    Ahora se ejecutan desde la carpeta, con nombres relativos.

---

## #25 — Diseño A: versiones completas del índice publicadas en Garage

- **Fecha:** 2026-11-25. **Decidida por:** Javier (Integrador), en el chat, tras comparar tres
  alternativas. Pendiente de contársela a Tomás. Concreta el Diseño A (`CLAUDE.md` §1, enunciado
  §3.1) y cumple §2.3 (colocación del índice, réplicas y regla de visibilidad).
- **Decisión:**
  1. **Construcción.** Los indexadores siguen escribiendo en MongoDB como hasta ahora (#12). Esa
     es la versión en construcción y la fuente de verdad del índice.
  2. **Publicación, como una tarea más.** Publicar es una tarea `publish` de la lista de tareas
     (#16), que reclama cualquier trabajador con el oficio de indexación, con su lease y su
     fencing token. Quien la reclama:
     - lee la versión vigente de MongoDB;
     - escribe en Garage una versión inmutable, `index/v<N>/`, con el índice, el catálogo de
       metadatos (título, autor, idioma y año, que usan `/books/{id}` y `/search/filters`) y su
       SHA-256;
     - cambia el puntero de versión solo si sigue siendo el suyo.

     Así queda en la matriz nodo × tarea, y la publicación no es un oficio nuevo (§2.2).
  3. **Distribución: cada instancia descarga ella misma.** Cada instancia de búsqueda mira el
     puntero cada pocos segundos; si hay versión nueva, la descarga, comprueba su suma, la carga
     en memoria y cambia de versión de golpe. `/search`, `/books/{id}` y `/search/filters`
     responden desde la memoria y desde la misma versión, sin pasar por MongoDB ni Garage.
  4. **Readiness de search.** Está lista si tiene una versión cargada y verificada, y no sabe que
     va más de T segundos por detrás de la última publicada. Si no puede leer el puntero (por
     ejemplo, con MongoDB caído), sigue lista con lo último que sabía. Cada respuesta dice qué
     versión sirve (cabecera `X-Index-Version`), para registrar las respuestas atrasadas
     (§5.2).
  5. **Cuándo se publica.** Cuando la indexación lleva X segundos parada, o cuando el cambio más
     antiguo sin publicar tiene más de T_max segundos, lo que llegue antes. También a mano desde
     el control, para los experimentos de frescura.
  6. **Regla de visibilidad.** Una actualización se ve en una instancia cuando esta carga una
     versión que la incluye. La frescura (§4.2) se mide hasta que **todas** las instancias
     elegibles la sirven. Mientras se publica, conviven dos versiones, así que la equivalencia de
     consultas (§4.1) y la integridad tras una caída (§5.3) se comprueban cuando todas han
     llegado a la misma versión.
  7. **Código.** Un adaptador en memoria para los puertos `search.Index` y `search.CatalogStore`.
     Los núcleos no cambian (`CLAUDE.md` §2.4).
- **Por qué:**
  - Es el ejemplo A del enunciado (§3.1): copias completas con versión y un mecanismo de
    publicación.
  - Es lo que menos código nuevo pide: reutiliza el indexador de MongoDB, la lista de tareas,
    Garage y el puntero de versión (#12, #14, #16).
  - Las consultas dejan de depender de MongoDB y de Garage, que en el Stage 2 eran el 94-97 % del
    coste de una consulta (H14), y siguen respondiendo si esas piezas caen.
  - Una instancia nueva, o un nodo vaciado, se pone al día sola desde Garage, sin copiar ficheros
    a mano (§2.3).
  - La readiness elegida mantiene la disponibilidad ante caídas de la infraestructura, saca de la
    pasarela a las instancias que se quedan atascadas y no provoca cortes al publicar.
- **Alternativas descartadas:**
  - **Fichas por libro en Garage, sin índice en MongoDB, aplicadas en cada instancia:** mejor
    frescura y coste de red proporcional al cambio, pero la versión deja de ser un número claro
    (cada instancia puede tener un subconjunto distinto de libros) y pide bastante más código. Se
    queda como mejora, y como una de las condiciones que cambiarían la recomendación con un
    corpus mucho mayor (§4.3).
  - **Cada instancia de búsqueda indexa los libros por su cuenta:** los indexadores dejarían de
    tener sentido como servicio (§2.1), el trabajo se multiplicaría por cada instancia y nadie
    garantizaría que dos instancias tengan el mismo estado.
  - **El publicador envía la versión a cada instancia:** tendría que conocer y alcanzar a todas,
    reintentar con las caídas, y una instancia nueva se perdería las publicaciones anteriores.
  - **Readiness solo con "tengo una versión cargada":** una instancia atascada serviría resultados
    viejos para siempre.
  - **Readiness con "tengo la última versión":** sin servicio si cae MongoDB, y un corte en cada
    publicación mientras las instancias cargan la nueva.
  - **Publicar cada T segundos, o cada K libros, o solo al parar la indexación:** demasiadas
    versiones durante una carga grande, libros sin publicar al final de una tanda, o ninguna
    publicación con un goteo continuo.
- **Costes y límites, que se miden y van al informe:**
  - el índice existe en tres sitios: MongoDB, Garage y la memoria de cada instancia (§3.1 pide
    comparar ese coste);
  - durante un cambio de versión, cada instancia tiene dos copias en memoria;
  - cada publicación cuesta lo mismo que todo el índice, aunque cambie un solo libro: con un
    corpus mucho mayor sería un límite;
  - la frescura será peor que con un índice compartido (Diseño B): esa es la comparación que
    interesa.
- **Pendiente:** primero, medir el tamaño de una versión y lo que tarda en publicarse, con los
  montones humo, base y base más actualización. Con esas medidas se fijan T, X y T_max, y se
  anotan aquí.
- **Implementación, paso 1 (2026-11-29).** Lo hizo Claude con libertad dada por Javier
  (Integrador): índice en memoria, exportación y servir desde un fichero, todavía sin la tarea
  `publish` ni Garage.
  1. **Paquete nuevo `internal/memindex`.** Es un cambio de estructura, ya añadido al árbol de
     `CLAUDE.md` §4. Contiene:
     - la foto de una versión: los libros publicados y, por palabra, sus libros con la frecuencia;
     - su fichero;
     - un adaptador en memoria de `search.Index` y `search.CatalogStore`.

     Da las mismas respuestas que MongoDB: AND, suma de frecuencias, desempate por ID, filtros,
     total antes de paginar y solo libros publicados. En el filtro de autor, pasa a minúsculas solo
     las letras ASCII del autor guardado, igual que `$toLower` de MongoDB (una "É" no cambia). Es a
     propósito: la equivalencia de los dos diseños (§4.1) importa más que tratar bien las tildes.
  2. **Formato del fichero: gob dentro de gzip,** con una cabecera que lleva el número de formato
     (`FormatVersion = 1`). Un fichero de otro formato, dañado o que no es una foto se rechaza con
     error, en lugar de leerse mal. Se calcula su SHA-256 al escribirlo y al leerlo.
     - gzip va al nivel más rápido. Medido con la base: escribir pasa de 4,6 s a 1,5 s, y el
       fichero de 20 a 24 MB. Publicar antes cuenta para la frescura; 4 MB más por instancia
       apenas se notan en la red del laboratorio.
  3. **Exportar es una opción del trabajador,** `worker -export-snapshot <fichero>`: exporta y
     termina. No va en el control, porque el control "solo apunta y vigila" (#16), y porque la
     exportación será de la tarea `publish` de un trabajador. Lee el puntero una vez, y solo los
     libros publicados con sus fichas.
  4. **Servir desde el fichero:** `worker -index-snapshot <fichero>`. El oficio de búsqueda carga
     la foto al arrancar y responde `/search`, `/books/{id}` y `/search/filters` desde memoria,
     sin MongoDB. Su readiness es la comprobación `index_snapshot` (foto cargada); la regla del
     retraso T llega con la publicación.
  5. **En memoria, las fichas se guardan compactas** (ID y frecuencia en 4 bytes cada uno): la
     base pasa de 160 a 110 MB.
- **Medido (orientativo, no es benchmark).** Entorno de Claude, 2 CPU, sin MongoDB: con los libros
  reales del espejo, el mismo tokenizer (H2) y el código final.

  | Montón | Libros | Palabras | Fichas | Fichero | Escribir | Leer y construir | Memoria | Consulta media en proceso |
  |---|---|---|---|---|---|---|---|---|
  | humo | 20 | 43.061 | 133.200 | 0,5 MB | 0,06 s | 0,06 s | 4,7 MB | 4 µs |
  | base | 1.000 | 770.969 | 6.007.787 | 24,3 MB | 1,6 s | 1,6 s | 110 MB | 0,1 ms |
  | base y actualización | 1.200 | 864.895 | 7.152.022 | 28,9 MB | 1,8 s | 1,8 s | 122 MB | 0,1 ms |

  Lo que más ocupa en memoria es el texto de las ~770.000 palabras; se puede compactar más si hace
  falta. Mientras se cambia de versión hay dos copias, así que hay que contar con el doble.
- **Medido en el portátil de Javier (2026-11-29, orientativo).** Windows y Docker Desktop, con el
  montón cargado por `scripts/measure_corpus_load.sh` y el trabajador ejecutado con `go run`:

  | Montón | Exportar desde MongoDB | Escribir | Fichero | Cargar | Memoria |
  |---|---|---|---|---|---|
  | humo | 1,0 s | 0,05 s | 0,5 MB | 0,06 s | 4,7 MB |
  | base | 50,9 s | 1,7 s | 23,3 MB | 1,8 s | 110 MB |

  Coincide con lo medido en el entorno de Claude, salvo la exportación, que allí no se pudo medir.
  **Exportar desde MongoDB es casi todo el coste de publicar.**
- **Valores fijados** (se revisan con las medidas del laboratorio):
  - cada instancia mira el puntero cada **2 s**;
  - se publica tras **X = 10 s** sin indexar, o como mucho cada **T_max = 120 s**;
  - **T = 120 s** de retraso máximo para seguir lista.

  **Por qué:**
  - publicar la base cuesta unos 51 s de exportación, ~1,7 s de escribir, la subida de 23 MB a
    Garage, y en cada instancia ~1 s de descarga y ~1,8 s de carga;
  - X tiene que ser mayor que el hueco normal entre dos libros indexados durante una carga (cientos
    de milisegundos), para no publicar a mitad de una tanda;
  - T_max acota la frescura con un goteo continuo de libros. Con 60 s, como se pensó al principio,
    y publicaciones de casi un minuto, se estaría exportando sin parar: unos 6 millones de fichas
    leídas cada minuto del mismo MongoDB que lleva la lista de tareas. Por eso 120 s;
  - T no depende de la exportación, porque cuenta desde que la versión ya está publicada (a partir
    de ahí, una instancia tarda unos 5 s en tenerla). Es generoso porque solo sirve para sacar de
    la pasarela a las instancias atascadas.

  **Frescura esperada con la base:** unos 70 s tras una tanda de libros, y hasta unos 3 minutos con
  un goteo continuo. Es el precio del Diseño A que tiene que medir la comparación con el B (§4.2).
- **Pendiente de la tarea `publish`: acelerar la exportación.** Opciones a medir:
  - decodificar las fichas sin reflexión;
  - leer por rangos de palabras en paralelo;
  - exportar solo lo que ha cambiado desde la versión anterior (la alternativa de las fichas por
    libro).

  Si no baja, se declara como límite del diseño.
- **Riesgo encontrado al fijar T:** si Garage no se puede leer justo después de publicarse una
  versión, todas las instancias sabrán que van atrasadas y ninguna podrá descargarla. Pasado T,
  todas dejarían de estar listas a la vez: un corte total, justo lo que la opción C quería evitar.
- **Decidido (2026-11-29, Javier, en el chat): no se castigan los fallos compartidos.** Una
  instancia deja de estar lista solo si va más de T por detrás y el motivo es suyo:
  - **es suyo:** su bucle de actualización lleva más de T sin intentarlo (está colgado), o el fallo
    es local (no puede escribir en disco, se queda sin memoria, no consigue cargar el fichero);
  - **es compartido, y sigue lista con su versión:** Garage no responde o tarda demasiado, la
    versión no está en Garage, o la suma del fichero de Garage no cuadra. Cualquier otra instancia
    fallaría igual.

  En los dos casos, cada respuesta lleva `X-Index-Version` y el log dice por qué va atrasada.

  **Complemento:** el publicador solo cambia el puntero después de subir la versión a Garage y
  comprobar que se puede leer, así que nunca anuncia una versión que no existe.

  **Por qué:** es la misma lógica que ya se aplica cuando no se puede leer el puntero. Así, un
  fallo de Garage nunca provoca un corte total, y las instancias rotas de verdad siguen saliendo de
  la pasarela. En la prueba de caídas, parar Garage tras publicar debe dar disponibilidad continua
  con respuestas atrasadas, registradas aparte (§5.2, §5.3).

  **Alternativas descartadas:**
  - **un T mucho mayor:** solo aplaza el corte, y una instancia rota sigue sirviendo resultados
    viejos durante mucho tiempo;
  - **comparar con las demás instancias:** ata la readiness a Consul, es difícil de probar y no
    funciona con una sola instancia;
  - **quitar T:** una instancia atascada se quedaría en la pasarela para siempre.
- **Pendiente de la tarea `publish`:** la exportación lee los libros y las fichas en dos lecturas
  separadas. Si se reindexa un libro a la vez, puede salir con parte de sus fichas.
  - Para exportar a mano, basta con no indexar mientras tanto.
  - Para `publish`: leer con `readConcern: snapshot` dentro de una sesión (MongoDB solo lo permite
    en un replica set, que llega con #26), o comprobar al terminar que ningún libro cambió.
- **Comprobado (2026-11-29), en el entorno de Claude, con Go 1.25.14:**
  - `gofmt`, `go vet` y `go test ./...` limpios. Los tests de MongoDB y Garage se saltan, porque no
    hay servidor;
  - tests de `internal/memindex`: los mismos casos que los de búsqueda de MongoDB, más fichero de
    ida y vuelta, formato ajeno, fichero dañado y escritura sin temporales a medias;
  - un test del trabajador que arranca la búsqueda desde una foto sin MongoDB y responde a los
    cuatro endpoints.

  **En el portátil de Javier (2026-11-29):**
  - los tests de la exportación contra MongoDB real pasan, incluido el que compara respuesta a
    respuesta la foto con MongoDB;
  - **equivalencia con `control -check-queries`** contra un trabajador que sirve desde la foto: 29
    de 29 con `smoke.json` (montón humo) y 29 de 29 con `base.json` (montón base);
  - el tiempo de exportar está en la tabla de arriba.
  - **Test que ya existía y fallaba a veces,** `TestIndexBookIsConcurrencySafeForSameBook`: borraba
    la base de datos y no volvía a crear el índice único `{term, book_id}`, así que 8 escrituras a
    la vez podían duplicar una ficha. Ahora crea los índices como hace el trabajador al arrancar.
    El programa nunca tuvo el fallo.
- **Implementación, paso 2 (2026-11-29): publicación a mano.** Es el PR (a) de los tres decididos en
  el chat, con libertad de Javier para concretar. Le seguirán la regla automática de X y T_max (b)
  y el bucle de actualización de búsqueda con la readiness (c).
  1. **Tipo de tarea `publish`.** En sus tareas, el número es la secuencia de la versión, no un
     libro: `publish:14` publica la versión 14. Así se reutilizan, sin cambios, el reclamo atómico,
     el lease, el fencing token y los reintentos (#16). Para que una `publish:13` no se confunda con
     el libro 13, las consultas por libro de la lista de tareas (`Pipelines`, `ResetFailed`) filtran
     por los tipos de libro (`tasks.BookKinds`). En los logs, su número sale como
     `snapshot_sequence`, no como `book_id`.
  2. **Núcleo `internal/indexpublisher`.** `Publisher.Publish(n)` sigue estos pasos:
     - lee el puntero; si ya nombra `n` o una posterior, no hace nada;
     - anota la hora de MongoDB (`hello`, `localTime`) como `exported_from`;
     - exporta la versión publicada a un fichero temporal;
     - lo sube a Garage como `index/snapshots/<n>.snapshot`;
     - **lo vuelve a leer y comprueba su SHA-256,** que es el complemento decidido;
     - mueve el puntero solo si sigue nombrando la versión que leyó al principio.

     Si otro movió el puntero mientras tanto, borra su subida y la tarea se reintenta (en el
     reintento verá el puntero en `n` o más, o publicará encima). Al publicar, borra de Garage la
     versión anterior a la previa: quedan la actual y la previa, como en #12. Se puede publicar `n`
     desde cualquier versión menor, así que una `publish` fallida no bloquea las siguientes.
  3. **Puertos y adaptadores** (`CLAUDE.md` §2.4):
     - `Exporter`: la exportación del paso 1;
     - `SnapshotStore`: `objectstore.Store` con `PutSnapshot`, `OpenSnapshot` y `DeleteSnapshot`;
     - `Pointer` y `Clock`: `mongodb.SnapshotPointer`, la colección `index_snapshots` con un solo
       documento `current` que se cambia con una escritura condicional. La primera publicación se
       crea con `upsert`; si dos compiten por crearla, gana una y la otra recibe "no movido".
  4. **En el trabajador,** el oficio de indexación ejecuta tareas `publish` (de una en una) solo si
     tiene `-object-store`. Los ficheros temporales van a la carpeta temporal del sistema.
  5. **`control -publish`** apunta `publish:<siguiente>`, espera a que termine (como mucho
     `-wait-timeout`) y escribe lo que nombra el puntero. Un `publish` fallido se vuelve a ofrecer
     con `-retry-failed`.
- **Comprobado (paso 2):** en el entorno de Claude, `gofmt`, `go vet` y `go test ./...` limpios.
  Hay tests con piezas falsas de:
  - publicar, no hacer nada si el puntero ya está, no mover el puntero si la relectura no cuadra;
  - borrar la subida si otro movió el puntero, y no mover nada si falla la exportación;
  - quedarse con la actual y la previa, y la primera publicación;
  - la petición del control: hecha, fallida y fin de la espera.

  Los tests contra MongoDB (puntero condicional, hora del servidor, tareas `publish` fuera de las
  consultas por libro) y contra Garage (subir, leer, borrar, que una versión no cuente como libro)
  se saltan sin servidor.

  En el portátil de Javier (2026-11-29), con el compose local y el conjunto de humo (20 libros):
  - `go test ./...` pasa con MongoDB y Garage levantados, incluidos esos tests;
  - `control -publish` dos veces: versiones 1 y 2, cada una subida y releída de Garage, ambas con
    531.382 bytes y la misma SHA-256 (`237cfec2…`);
  - `worker -export-snapshot` sobre los mismos datos, con el binario de la imagen, da esa misma
    SHA-256: lo publicado es exactamente lo exportado.

  **Una SHA-256 de versión solo se compara entre ficheros hechos con el mismo binario.** La misma
  exportación con `go run` en el portátil (Go 1.27.1) dio otra huella y 503.913 bytes, con los
  mismos libros, términos y postings: la imagen compila con Go 1.25 y el gzip de las dos versiones
  no comprime igual. No afecta al sistema: la SHA-256 solo se usa para comprobar que lo descargado
  es lo subido, y en el laboratorio todas las máquinas corren las mismas imágenes del paquete.

- **Implementación, paso 3 (2026-11-30): publicación automática.** Es el PR (b). Javier aprobó en
  el chat la propuesta de quién decide y cómo.
  1. **Quién decide.** Cada trabajador con el oficio de indexación, `-object-store` y la regla
     encendida mira cada **2 s** si toca publicar y, si toca, apunta `publish:<puntero+1>`. No hay
     líder: el identificador de la tarea es el mismo para todos, así que si cuatro la apuntan a la
     vez queda una sola. Si se cae el trabajador que la apuntó, la tarea sigue en la lista y la
     reclama otro (#16). `control -publish` apunta la misma tarea, así que la publicación a mano y
     la automática no chocan.
  2. **Cuándo toca.** Todo sale de MongoDB y con su hora (`hello`, la misma que escribe
     `completed_at` con `$$NOW`), sin depender del reloj de ningún trabajador:
     - **cambios sin publicar:** las tareas `index` terminadas bien (`done`) con `completed_at`
       posterior al `exported_from` de la versión publicada; si no hay ninguna publicada, todas;
     - toca si la última de ellas terminó hace **X** o más (`-publish-quiet`), o si la primera
       terminó hace **T_max** o más (`-publish-max-wait`), lo que llegue antes;
     - también toca, enseguida, si la versión del índice de MongoDB (`index_versions`) ya no es la
       de la versión publicada, por ejemplo tras una reconstrucción. Solo cuenta si ya se publicó
       algo: un clúster vacío no publica una versión vacía;
     - una tarea fallida no cuenta: no cambió el índice.

     Un libro que termina mientras se exporta puede estar o no en esa versión; como su
     `completed_at` es posterior a `exported_from`, cuenta como pendiente y provoca otra
     publicación. En el peor caso es una publicación de más, nunca un libro que no llega.
  3. **Publicación fallida.** Si `publish:<n>` agota sus reintentos (por ejemplo, con Garage caído),
     queda `failed` con su motivo (`last_error`) y la línea `[TASKS] task failed` en el log. Pasado
     **T_max** desde el fallo, la regla la vuelve a ofrecer (pendiente y sin intentos), con una
     escritura condicional para que solo la reabra un trabajador. Así una caída de Garage no
     congela el Diseño A para siempre, y tampoco lo machaca a reintentos.
  4. **Configuración.** `-publish-quiet` (X) y `-publish-max-wait` (T_max, 2 min por defecto).
     **Apagada por defecto** (`-publish-quiet 0`): solo las configuraciones del Diseño A la
     encienden, con 10 s y 120 s. Encendida en el Diseño B, sus trabajadores exportarían versiones
     que nadie usa y cargarían MongoDB, y eso falsearía la comparación. Encenderla sin
     `-object-store` es un error al arrancar. En el clúster se enciende con una línea
     `PUBLISH_QUIET=10s` en el fichero de máquinas, que `node.sh` pasa a todos los trabajadores.
  5. **Coste.** Cada comprobación lee el puntero, la versión del índice y la hora de MongoDB, y hace
     dos lecturas de la lista de tareas con un índice nuevo `{kind, state, completed_at}`. Mientras
     toca publicar, también una escritura que no cambia nada si la tarea ya existe. Con cuatro
     trabajadores, unas diez operaciones por segundo, poco al lado de las de indexar.
  6. **Logs:** `[PUBLISH] publication requested`, con el motivo (`quiet`, `max_wait` o
     `index_version`), la secuencia y la primera y última tarea sin publicar, y `[PUBLISH] failed
     publication offered again`. Sirven para medir cuánto tarda en publicarse un cambio (§4.2).
- **Comprobado (paso 3):** en el entorno de Claude, `gofmt`, `go vet` y `go test ./...` limpios.
  Hay tests con piezas falsas de la regla:
  - sin cambios no publica, y sin versión publicada lee los cambios desde el principio;
  - publica la primera versión cuando la indexación lleva X parada, y no mientras sigue;
  - T_max gana a un goteo continuo, y lee desde el `exported_from` de la versión publicada;
  - una versión nueva del índice se publica enseguida, pero un clúster vacío no publica nada;
  - una tarea ya existente solo se vuelve a ofrecer pasado T_max desde su fallo;
  - si falla una lectura no apunta nada, y no acepta una regla sin tiempos.

  También del trabajador: apagada por defecto, encendida con las flags, tiempos imposibles
  rechazados y error si se enciende sin `-object-store`. Los tests contra MongoDB (las tareas
  `index` hechas desde un momento, sin contar ingestas ni fallos, y la reapertura condicional de una
  tarea fallida) se saltan sin servidor.

  En el portátil de Javier (2026-11-30), con el compose local:
  - `MONGO_DATABASE=boogle_test go test ./...` pasa entero con MongoDB, incluidos esos tests;
  - montón humo con `PUBLISH_QUIET=10s`: la última tarea `index` terminó a las 18:53:41.426 y
    `publish:1` se pidió a las 18:53:52.987 (`reason=quiet`), es decir, X más como mucho una
    comprobación. Se publicó en 1,3 s con la SHA-256 de siempre (`237cfec2…`);
  - en un stack vacío, un libro indexado a las 19:03:01.423 da `publish:1` a las 19:03:11.761;
  - en las dos pruebas, ninguna publicación más en los 10–20 s siguientes: la marca
    `exported_from` deja de contar lo ya publicado.

  **Cuidado con el compose local:** `PUBLISH_QUIET` tiene que estar en todas las órdenes de
  `docker compose`, no solo en la primera. Si falta, el compose ve otro comando para `indexing` y
  recrea el contenedor con la regla apagada (pasó en el ensayo). `node.sh` no tiene ese problema:
  relee el fichero de máquinas en cada orden.

- **Implementación, paso 4 (2026-12-01): cada instancia de búsqueda sigue las versiones.** Es el
  PR (c). Javier aprobó en el chat la propuesta.
  1. **Cómo se enciende.** Flag `-search-index`: `datamart` (por defecto, como hasta ahora) o
     `snapshots`. Con `snapshots`, la búsqueda sirve la última versión publicada en Garage y no
     consulta MongoDB para responder. Se pone con `SEARCH_INDEX=snapshots` en los compose y en el
     fichero de máquinas; con `PUBLISH_QUIET` forma la configuración del Diseño A. Sin
     `-object-store` es un error al arrancar. `-index-snapshot <fichero>` se queda para pruebas.
  2. **Bucle.** Cada **2 s** lee el puntero (`index_snapshots`). Si anuncia una secuencia mayor que
     la cargada, descarga la versión de Garage **directamente a memoria, sin disco**: lee el
     fichero, calcula su SHA-256 y lo descomprime a la vez. Solo si la suma y el tamaño coinciden
     con los del puntero, la cambia de golpe por la anterior. Cada intento tiene un tope de
     **60 s**.
  3. **De quién es cada fallo** (regla de readiness decidida el 2026-11-29):
     - **compartido**, sigue lista con su versión: no se puede leer el puntero, Garage no responde
       o corta la descarga, o la suma o el tamaño no cuadran;
     - **suyo**, deja de estar lista si va más de T por detrás: la suma cuadra, pero no consigue
       cargar el fichero (por ejemplo, un binario viejo que no entiende el formato);
     - **colgado**, deja de estar lista: su bucle lleva más de T sin terminar un intento. Gracias
       al tope de 60 s, un Garage lento cuenta como fallo compartido, no como cuelgue;
     - **sin ninguna versión cargada no está lista.** En el Diseño A, un clúster sin ninguna versión
       publicada no tiene búsqueda hasta la primera publicación; se cuenta en el informe.

     T es la flag `-snapshot-max-lag` (2 min por defecto). La comprobación de readiness es
     `index_snapshot`, y su detalle dice qué versión sirve, cuál es la última que conoce, cuánto
     va por detrás y por qué. En este modo la búsqueda no comprueba MongoDB: si cae, sigue lista.
  4. **Qué versión anuncia.** `X-Index-Version` lleva la secuencia de la versión servida, en
     `/search`, `/books/{id}` y `/search/filters`. Cada petición se queda con la versión que había
     al empezar, aunque a mitad de la petición se cargue otra, así que la cabecera siempre cuadra
     con la respuesta. Con `-search-index datamart` no se envía. La pasarela añade
     `index_version=` a cada línea de su log, para contar las respuestas atrasadas en las pruebas
     de caídas (§5.2). La cabecera queda en la especificación OpenAPI.
  5. **Logs:** `[SEARCH] index snapshot loaded`, con secuencia, versión del índice, libros, bytes,
     tiempos de descarga y de carga, y `published_at`, para medir la frescura (§4.2). Cada fallo
     sale en `[SEARCH] index snapshot update failed`, con su tipo (`shared` o `local`).
  6. **Compose local:** el contenedor `search` pasa a comprobar su salud con `/health/live`, como
     las trabajadoras del clúster. Con `SEARCH_INDEX=snapshots`, un stack vacío no está listo
     hasta la primera versión, y la pasarela no arrancaría nunca si esperara a la readiness. La
     pasarela ya enruta por readiness a través de Consul.
- **Comprobado (paso 4):** en el entorno de Claude, `gofmt`, `go vet` y `go test ./...` limpios.
  Hay tests de:
  - el contenedor en memoria: no responde sin versión, cambia de versión de golpe, y una petición
    fijada sigue con su versión aunque se cargue otra;
  - el bucle con piezas falsas: sin versión publicada no está lista, carga y queda lista, solo
    descarga si cambia la secuencia;
  - la readiness: los fallos compartidos (falta en Garage, suma distinta, puntero ilegible) nunca
    la quitan; un fallo suyo la quita pasado T y se recupera con la versión siguiente; un bucle
    parado la quita;
  - el trabajador: flags, `snapshots` sin `-object-store` rechazado, y la cabecera con la versión
    del inicio de la petición.

  La especificación OpenAPI no se pudo regenerar aquí (sin acceso a `proxy.golang.org`).

  En el portátil de Javier (2026-12-01), compose local con `SEARCH_INDEX=snapshots` y
  `PUBLISH_QUIET=10s`:
  - `go generate ./cmd/worker/search.go` regenera la especificación con `X-Index-Version` en los
    tres endpoints, y `MONGO_DATABASE=boogle_test go test ./...` pasa entero;
  - con el stack vacío, la pasarela responde 503: ninguna búsqueda está lista;
  - montón humo: la versión 1 se publicó a las 09:37:45.288 y la búsqueda la cargó a las
    09:37:47.372 (116 ms de descarga, 31 ms de construcción), con la SHA-256 de siempre;
  - `-check-queries`: 29 de 29, todas con `index_version=1`, y 29 líneas con `index_version=1` en el
    log de la pasarela;
  - un libro más: la búsqueda pasa sola a la versión 2, y la respuesta lleva `X-Index-Version: 2`;
  - MongoDB parado 45 s: la búsqueda sigue lista y respondiendo `200` con su versión. La readiness
    dice `last attempt failed (shared)`, el log registra el fallo y, al volver MongoDB,
    `index snapshot updates work again`.

  Dos detalles salidos del ensayo:
  - con MongoDB caído, cada intento tarda hasta 30 s en fallar, porque es lo que el driver espera
    a encontrar el servidor. Está por debajo del tope de 60 s, así que no cuenta como cuelgue;
  - en Git Bash, `control -check-queries /usr/share/…` necesita `MSYS_NO_PATHCONV=1`, como cualquier
    ruta que empiece por `/` dentro de un contenedor; `node.sh` ya lo pone.
- **Medido en el laboratorio (2026-12-02, `results/lab-2026-12-02-base/README.md`).** Base de
  1020 libros en las cinco máquinas, con la publicación automática encendida:
  - exportar el índice entero de MongoDB: **21,4 s** (51 s en el portátil); escribir el fichero de
    24,7 MB, 1,1 s; subirlo a Garage y releerlo, 0,5 s. La tarea `publish` entera, 23,0 s;
  - la versión quedó publicada unos **34 s después del último libro indexado**: 10,8 s de espera
    (X) más la tarea;
  - pidió la publicación una trabajadora (`pc-1423`) y la ejecutó otra (`pc-1416`). Una sola tarea,
    sin líder.
- **Velocidad de la exportación (2026-12-02): no se acelera.** Propuesto a Javier tras las medidas.
  Con 21 s de exportación en este hardware, la frescura tras una tanda queda en ~34 s, y con un
  goteo continuo en ~2,5 min (T_max más la tarea). Una exportación incremental, o desde varios
  procesos a la vez, añadiría código y fallos posibles a cambio de segundos. Esto se reporta como el
  coste del Diseño A en la comparación de frescura (§4.2). Se revisa solo si la Fase 4 pide un
  corpus mucho mayor: la exportación crece con los postings (6,1 millones aquí), y MongoDB guarda
  una lectura `snapshot` 5 minutos por defecto (#26).
- **Implementación, paso 5 (2026-12-02): el despliegue propio del Diseño A.** Lo hizo Claude con el
  visto bueno de Javier al plan del día.
  1. **Cómo se elige el diseño.** Una línea `DESIGN=a` en el fichero de máquinas. `node.sh` carga
     entonces `deploy/design-a/design.env` (`PUBLISH_QUIET=10s`, `PUBLISH_MAX_WAIT=2m`,
     `SEARCH_INDEX=snapshots`) para cada clave que el fichero de máquinas no fije él mismo. También
     añade los `deploy/design-a/compose.<tipo>.yml` que existan: el Diseño A no necesita ninguno,
     y el B los usará para lo suyo. Así cada diseño tiene su configuración de despliegue separada
     (§6.2) sin copiar los compose comunes, y añadir el B no toca nada del A.
  2. **Documentación** en inglés (`docs/design_a.md`): topología, dónde viven los documentos y el
     índice y cuántas copias tienen, cómo se publica, cuándo se ve una actualización (con las
     medidas del laboratorio), la readiness, las dependencias y el límite de fallos (§2.3).
  3. **Matriz nodo×tarea** (`scripts/node_task_matrix.sh`): sale de los logs que trae
     `collect.sh`. Cuenta, por trabajadora, las tareas de ingesta, indexación y publicación
     terminadas y las búsquedas servidas, con un ID de ejemplo de cada. Comprueba también que cada
     libro se ingirió e indexó una sola vez, y cuenta los indexados en otra máquina. Con
     `results/lab-2026-12-02-base/` da lo mismo que la tabla hecha a mano de su `README.md`.
  4. **Ensayo completo en el portátil (2026-12-02).** Javier, con `single-host.hosts` más
     `DESIGN=a`: una máquina de infraestructura y tres trabajadoras en un solo ordenador (`w1` y
     `w2` con los tres oficios, `w3` solo búsqueda), y un replica set de tres miembros. Los
     resultados no se suben (`results/rehearsal-*`), porque un solo ordenador no cuenta como
     clúster.
     - **Montón humo, 20 libros.** La pasarela respondió 503 hasta la primera versión, y las tres
       búsquedas cargaron cada versión en unos 2 s. `-check-queries` dio 29 de 29, todas con
       `index_version=2`. `collect.sh` y `node_task_matrix.sh` funcionan: ingestas, indexaciones,
       publicaciones y búsquedas fueron `w1` 10/11/1/10, `w2` 10/9/1/10 y `w3` 0/0/0/9. Ningún
       libro se repitió, y 13 se indexaron en otra máquina.
     - **Una versión parcial.** En el portátil cada libro tarda ~21 s en indexarse, más que X
       (10 s). La regla vio 10 s sin tareas nuevas a mitad de la carga y publicó la versión 1 con
       19 libros, y la 2 con los 20 llegó 16 s después. No es un fallo: cada versión es una foto
       coherente (sesión `snapshot`, #26), y la siguiente la completa. Pero X tiene que ser mayor
       que el hueco entre dos tareas `index` terminadas, o se paga una exportación de más. En el
       laboratorio la base va a 26 libros/s, así que 10 s sobran.
     - **Caída de una trabajadora con datos.** A los 8 s de una carga de 30 libros se mataron a la
       vez el trabajador de `w2` y su `mongod`. La carga acabó igual: `indexed=30 failed=0` en
       53 s. `w1` y `w3` cargaron la versión 3 (50 libros) unos 20 s después del último libro, y
       la búsqueda respondió `200` con `X-Index-Version: 3`. Al volver con `node.sh up`, `w2`
       cargó la versión 3 y el replica set quedó con un primario y dos secundarios.
     - **La traza de descubrimiento tenía dos fallos, ya corregidos.**
       - Esperaba a que `JOIN_CMD` terminara antes de mirar Consul, y `node.sh up` tarda 13–17 s
         porque espera a que los contenedores estén sanos. Los tiempos del *join* eran "cuándo
         empecé a mirar": la primera petición servida (+13,4 s) salía antes que `consul_passing`
         (+17,2 s). Ahora `JOIN_CMD` va en segundo plano. Repetida: registro +10,4 s, `passing`
         +14,6 s, en la pasarela +14,6 s, primera petición +15,5 s, sin ninguna petición fallida
         en las tres fases.
       - Cada cambio se fechaba después de las dos consultas y del registro del estado. En Git
         Bash cada proceso tarda en arrancar, así que una vuelta del bucle dura 1–3 s y Consul
         parecía ir por detrás de la pasarela. Ahora cada cambio se fecha al volver la consulta que
         lo vio. Aun así la resolución es una vuelta, así que los tiempos que se publiquen salen
         de las máquinas Linux del laboratorio.
     - **Detalles.**
       - En git, `scripts/trace_discovery.sh` no tenía permiso de ejecución: en Fedora habría dado
         "Permission denied". Ya lo tiene.
       - En el portátil, `collect.sh` subió también salidas antiguas de `control` que quedaban de
         otros ensayos. No cambia la matriz, que solo lee los logs de las trabajadoras, y en el
         laboratorio cada sesión empieza con el paquete limpio.
     - **Clave SSH en el laboratorio.** `entrar` no tiene contraseña, y el SSH de Fedora no acepta
       contraseñas vacías, así que `ssh-copy-id` no sirve. `pc-1427` sirve su clave pública
       durante 2 minutos desde una carpeta que solo contiene esa parte, y `pc-1416` la añade a su
       `authorized_keys` (`RUNBOOK.md`, S1, paso 4).

## #26 — Los libros y la lista de tareas se replican en varias máquinas

- **Fecha:** 2026-11-25. **Origen:** sugerencia del profesor en el laboratorio del 2026-11-25,
  recogida por Javier (Integrador). Corrige #20 en lo que toca a MongoDB y Garage.
- **Decisión:**
  - Además del índice, que es lo que distingue al Diseño A del B, los libros (Garage) y la lista
    de tareas (MongoDB) dejan de vivir en una sola máquina.
  - Garage guarda cada libro en nodos de máquinas distintas, como ya preveía #14.
  - MongoDB pasa a ser un replica set. Las escrituras de publicación usan `w: majority` y las
    lecturas `readConcern: majority`, como pedía H3.
  - Es igual en el Diseño A y en el B, para que en las ejecuciones pareadas solo cambie el índice
    (§4.1).
- **Por qué:**
  - Responde a §2.3 (colocación y durabilidad de los documentos) con más de una copia en más de
    una máquina, en lugar de declarar una sola máquina como dependencia.
  - Una caída de una máquina ya no para la ingesta ni la indexación en ninguno de los dos diseños.
  - Separa bien réplica de datos y réplica de servicio (§2.1).
- **Consecuencias conocidas:**
  - Garage con 3 copias necesita 2 de las 3 máquinas que guardan un libro (#14), y un replica set
    necesita la mayoría de sus miembros. Si en la prueba de 2-3 nodos caen las que no deben, la
    ingesta y la indexación se paran. Lo que pase del límite que se declare se etiqueta como
    *limit test*. En el Diseño A, las búsquedas siguen respondiendo.
  - Sus procesos gastan recursos en las máquinas que se miden, y eso entra en los recursos por
    nodo (§4.2).
  - Hay más trabajo cada miércoles: las máquinas llegan vacías (#9) y hay que montar los nodos de
    Garage y el replica set con un script ensayado.
  - Si el Diseño B acaba usando MongoDB troceado (#3), parte del trabajo del replica set se
    aprovecha.
- **Colocación y límite (2026-12-01).** Decididos por Javier (Integrador) en el chat, tras comparar
  tres opciones de copias, dos colocaciones y dos maneras de tratar lo que queda en una máquina.
  1. **Tres máquinas de datos: `pc-1427`, `pc-1424` y `pc-1423`.** MongoDB es un replica set de 3
     miembros y Garage guarda 3 copias (`replication_factor = 3`, modo `consistent`), un nodo de
     almacenamiento en cada una de esas máquinas y cada nodo en su propia zona. `pc-1427` es el
     primario preferente de MongoDB (más prioridad), por su memoria. `pc-1415` y `pc-1416` no
     guardan datos. Las cuatro trabajadoras siguen siendo `pc-1424`, `pc-1423`, `pc-1415` y
     `pc-1416`; `pc-1427` no lleva trabajadora, para que las medidas comparen máquinas iguales.
  2. **Acceso sin punto único.**
     - MongoDB: todos los procesos reciben la lista de los tres miembros en la URI
       (`replicaSet=…`), y el driver sigue al primario cuando cambia.
     - Garage: en `pc-1415` y `pc-1416` corre un **nodo pasarela** de Garage, que se une al clúster
       sin guardar datos y sirve S3. Cada trabajadora usa el Garage de su propia máquina
       (`-object-store` local). Si cae una máquina, cae con ella su Garage y también sus
       trabajadoras, así que nadie se queda sin libros por culpa de otra máquina.
  3. **Lo que sigue en una sola máquina:** la pasarela (nginx) y el servidor Consul, en `pc-1427`. Se
     declaran como dependencias fuera del límite de fallos: si cae `pc-1427`, no hay búsqueda
     pública. Ya se midió que con Consul caído la pasarela sigue enrutando con el último reparto
     (40 de 40 búsquedas). Replicar Consul (3 servidores) y la pasarela (una por máquina, con el
     generador de carga repartiendo entre ellas) queda como trabajo futuro en el informe. El
     espejo y el generador de carga están en el sexto ordenador, que nunca se tira (#22).
  4. **Coherencia.**
     - Todas las escrituras de MongoDB con mayoría (`w: majority`, lo que MongoDB ya hace por
       defecto en un replica set sin árbitro). Un lease aceptado sin mayoría podría deshacerse al
       cambiar el primario; el token de cerco sigue ahí, pero no se pone a prueba.
     - Las lecturas del puntero de versiones y de la lista de tareas, al primario con
       `readConcern: majority`.
     - La exportación del Diseño A lee con `readConcern: snapshot`, así que la versión exportada es
       exactamente un estado de MongoDB. Cierra la carrera de la exportación aceptada como límite
       en #25.
  5. **Límite de fallos declarado**, igual en los dos diseños: el sistema sigue funcionando
     (ingesta, indexación y búsqueda) con **cualquier combinación de máquinas caídas que no incluya
     `pc-1427` y que incluya como mucho una de `pc-1424` y `pc-1423`**. Son hasta 3 de las 5 a la
     vez (`pc-1415`, `pc-1416` y una de las dos), así que los escenarios de 1, 2 y 3 nodos (§5.1)
     caben en el límite.
     - **Limit tests:** `pc-1424` y `pc-1423` a la vez. MongoDB y Garage pierden la mayoría, y la
       ingesta y la indexación se paran. En el Diseño A las búsquedas siguen respondiendo desde
       memoria con la última versión, con fallos compartidos que no quitan la readiness (#25). Es
       un contraste medible con el Diseño B.
     - **Fuera del límite:** `pc-1427`, por la pasarela.
- **Opciones descartadas:**
  - **Cinco máquinas de datos.** Un replica set de 5 aguantaría 2 caídas cualesquiera, pero Garage
    con factor 3 repartido en 5 nodos no: con dos caídas dejarían de leerse solo los libros con
    copias en esas dos máquinas, una caída parcial difícil de medir y de explicar. Garage
    recomienda y da soporte a factor 3. Además gastaría más en todas las máquinas y alargaría el
    montaje.
  - **Dos copias.** Un replica set de 2 no elige primario si cae uno, y Garage con factor 2 deja de
    escribir con un nodo caído: no aguanta ni la caída obligatoria de 1 nodo. Tampoco un árbitro de
    MongoDB: con un miembro con datos caído, las escrituras con mayoría se bloquean.
  - **Tres trabajadoras con datos y `pc-1427` solo de entrada.** Bajaría el límite a 2 máquinas y
    cargaría tres de las cuatro trabajadoras medidas en vez de dos.
  - **Una lista de direcciones de Garage con reintento en el adaptador, o un balanceador delante.**
    Lo primero es más código propio que probar; lo segundo, otro punto único.
- **Consecuencias:**
  - `pc-1424` y `pc-1423` cargan con un MongoDB y un Garage además de su trabajadora, y
    `pc-1415` y `pc-1416` con un Garage sin datos. Se reporta por nodo (§4.2), separando réplicas de
    datos y réplicas de servicio (§2.1).
  - El fichero de máquinas tiene que decir qué máquinas guardan datos.
  - El montaje de cada miércoles añade un paso, que se ejecuta una vez en `pc-1427` cuando las
    cinco están arriba: iniciar el replica set y el reparto de Garage, y crear el bucket y la
    clave. Se estima en unos 5 minutos más, y se ensaya en el portátil con varios contenedores.
  - Si el Diseño B acaba siendo MongoDB troceado (#3), sus trozos se suman a esta colocación y
    pesan más en 5 máquinas: hay que tenerlo en cuenta al decidir #3.
- **Recorte (2026-12-02): Garage no se replica.** Decidido por Javier al planificar la entrega del
  2026-12-13. Garage se queda con un solo nodo en `pc-1427`, como dependencia declarada fuera del
  límite de fallos, junto a la pasarela y el servidor Consul.
  - El límite declarado no cambia: `pc-1427` ya estaba fuera por la pasarela.
  - Se ahorran unas 6 horas y el riesgo de montar tres nodos de Garage y dos pasarelas en cada
    sesión.
  - Replicar Garage queda como trabajo futuro en el informe, como Consul y la pasarela. El replica
    set de MongoDB sí se hace, porque protege la lista de tareas y el datamart.
- **Implementación, paso 1 (2026-12-01): replica set de MongoDB.** Es el PR (d). Javier aprobó en el
  chat la propuesta y el formato del fichero de máquinas.
  1. **Fichero de máquinas.** La palabra `data` al final de la línea marca las máquinas con un
     miembro del replica set. En el ensayo de un solo ordenador, `mongo=N` mueve su puerto, como
     `port=` y `serf=`. `scripts/node.sh` arma con ellas `MONGO_URI`
     (`mongodb://a,b,c/?replicaSet=boogle`) para todos los procesos. Sin ninguna máquina `data`, se
     niega a arrancar.
  2. **Compose.** MongoDB sale de `deploy/compose.infra.yml` y pasa a `deploy/compose.data.yml`.
     `node.sh` lo añade al compose propio de cada máquina `data`, en el mismo proyecto, así que
     `up` y `down` lo arrancan y paran con el resto de la máquina. El nombre de cada miembro es su
     IP de LAN y su puerto publicado; dentro del contenedor, `mongod` escucha en 27017.
  3. **Orden de montaje.** El replica set solo se inicia con todos sus miembros arrancados, y las
     trabajadoras no arrancan bien sin primario. Por eso hay dos órdenes nuevas:
     - `node.sh data <máquina>` en cada máquina `data`, que arranca solo su MongoDB;
     - `node.sh init <máquina>` una vez, en una máquina `data`, que inicia el replica set (la infra
       con prioridad 2, las otras con 1) y espera a tener primario. Si ya existía, no hace nada.

     Después, `up` en todas, como antes. Una máquina `data` que vuelve tras una caída solo necesita
     `up`: su miembro se reincorpora, y uno vaciado copia los datos de los demás.
  4. **Código.** Todos los clientes escriben con `w: majority` y leen con `readConcern: majority`.
     La exportación del Diseño A lee en una sesión de tipo `snapshot`: puntero de versiones, libros y
     postings salen de un mismo estado confirmado, aunque se esté indexando. MongoDB guarda una
     instantánea 5 minutos por defecto, y eso acota lo que puede durar una exportación (la de la
     base tardó 51 s en el portátil).
  5. **Compose local y pruebas.** El MongoDB de `docker-compose.yml` pasa a ser un replica set de un
     miembro, que su healthcheck inicia la primera vez; solo está sano cuando es primario. Así, las
     escrituras con mayoría y las lecturas `snapshot` funcionan igual en el portátil y en los
     tests. Los clientes se conectan directamente a esa dirección, así que el nombre del miembro
     (`mongo:27017`) no tiene que resolverse fuera de la red de compose. `docs/mongodb.md` explica
     cómo arrancar un servidor local igual.
  6. **Paquete.** La imagen de MongoDB la necesitan las máquinas `data`: `fetch.sh` acepta
     `infra,data` y `worker,data`. Una trabajadora `data` descarga unos 300 MB más.
     `net_check.sh` comprueba el puerto de MongoDB en las máquinas `data`.
- **Comprobado (paso 1):** en el entorno de Claude, `gofmt`, `go vet` y `go test ./...` limpios. Hay
  un test de que los clientes escriben y leen con mayoría. `node.sh env` resuelve la URI y la marca
  `data` con el fichero de ejemplo, y la configuración del replica set sale con la infra en
  prioridad 2. No se pudo arrancar MongoDB aquí.

  En el portátil de Javier (2026-12-02):
  - el compose local arranca su replica set de un miembro como `PRIMARY`, carga el montón humo, y
    `MONGO_DATABASE=boogle_test go test ./...` pasa entero, con la exportación `snapshot` incluida;
  - en el ensayo de un solo ordenador, `data` en tres máquinas, `init` y `up` en cuatro dejan el
    replica set con `:27017` (la infra) `PRIMARY` y los otros dos `SECONDARY`. Además, cuatro
    agentes `alive` y tres búsquedas en el reparto;
  - montón humo por el clúster y 29 de 29 respuestas;
  - **primario parado a mitad de una carga de 100 libros** (16:18:10): `:27019` pasó a `PRIMARY`,
    y la carga terminó con `indexed=100 failed=0`, sin libros perdidos ni repetidos. Tardó
    2 min 40 s, frente a unos 100 s sin la caída: las tareas en vuelo esperan a que el driver
    encuentre el nuevo primario o a que venza su lease de 30 s. Con `node.sh up`, `:27017`
    volvió y recuperó el primario por su prioridad.

  En un solo portátil, con los tres `mongod` en el mismo disco y las escrituras con mayoría, la
  carga va a ~1 libro/s. En el laboratorio cada miembro tiene su máquina. El coste de escribir con
  mayoría se mide allí en las dos configuraciones.
- **Coste medido en el laboratorio (2026-12-07):** la carga de la base (1.000 libros) pasó de
  37,9 s con un solo `mongod` (2026-12-02) a 71,7 s con el replica set en el Diseño A
  (`lab-2026-12-07-design-a`), y tardó 103,8 s en el Diseño B (`lab-2026-12-07-design-b`). El paso
  de indexar va de 1,16 s a 2,14 s (A) y 3,14 s (B); la ingesta no cambia (~0,4 s). Son una sola
  ejecución por día y paquetes distintos: una indicación, no una comparación emparejada (§4.1).
  Las sumas SHA-256 de las versiones 1 y 2 del A son las mismas que el 2026-12-02.

---

## #27 — Reparto hasta la entrega; cada tarea con su entrada, su salida y a quién pasa

- **Fecha:** 2026-12-04. **Decidida por:** Tomás (Integrador), en nombre del grupo.
- **Decisión:**
  - Cada tarea que queda hasta la entrega tiene un responsable en `PLAN.md` ("Reparto hasta la
    entrega"). No cambian los roles de `CONTEXT.md` §4: solo el Integrador escribe código,
    despliegue, scripts y `docs/report`.
  - Cada tarea lleva tres líneas:
    - **Entra si:** lo que tiene que estar hecho antes de empezarla;
    - **Hecha si:** la comprobación de que está terminada del todo;
    - **Pasa a:** a quién se avisa al acabar, y de qué.
  - **Al empezar**, el responsable hace `git pull`, lee "Tarea inmediata" y comprueba su "Entra
    si" en el repo, no de memoria. Si no se cumple, no empieza: lo anota en el Inbox y avisa a
    quien tenía la tarea anterior.
  - **Al acabar**, comprueba su "Hecha si" y avisa a quien indica "Pasa a" por el grupo del
    equipo.
    - El Integrador marca la tarea en `PLAN.md`, en el commit que la cierra.
    - Laboratorio y Auditoría solo pueden tocar el Inbox de `PLAN.md` (`CLAUDE.md` §6). Ahí
      apuntan "Hecho: <tarea>", con fecha y dónde está la evidencia, y el Integrador la marca.
  - Los cinco van a todas las sesiones de laboratorio. Dirige cada sesión quien figura en el
    reparto; el resto atiende una máquina cada uno.
  - **Cambio (2026-12-08, decidido por Tomás):** cada sesión la dirige el Integrador del momento,
    Tomás o Javier según el relevo, como ya se hizo en la S1 y la S2. Con su Claude, pone los
    comandos de cada máquina en el documento de Google compartido, y los demás pegan allí las
    salidas para que él se las pase a Claude. Alejandro y Carlos atienden máquinas como el resto
    y siguen a cargo del vídeo (P4). Sustituye a "Lo dirigen Alejandro y Carlos" en L4, L6 y L7.
- **Por qué:**
  - Quedan nueve días y cuatro sesiones encadenadas. Si una tarea empieza sin que esté lista la
    anterior, se pierde tiempo de laboratorio, que es el recurso más escaso.
  - El "Entra si" de cada tarea vuelve a comprobar el "Hecha si" de la anterior. Así cada entrega
    la revisan dos personas sin trabajo extra.
  - Es el mismo principio que el protocolo de relevo entre cuentas, extendido a todo el equipo.
- **Alternativa descartada:** repartir solo por días, sin condiciones de entrada y salida. Un
  retraso o un fallo se descubriría al llegar al laboratorio, no antes.

## #28 — Diseño del experimento: pregunta, carga, configuraciones, medidas, tiempos y caídas

- **Fecha:** 2026-12-04. **Decidida por:** Tomás (Integrador), nivel a nivel en el chat. Es la tarea
  E1 del reparto (#27) y el punto "antes de medir" de la Fase 4 (enunciado §4.1).
- **1. La pregunta.** Se plantea como la decisión de una empresa. Una biblioteca digital pone en
  producción su buscador, con muchas búsquedas y actualizaciones de vez en cuando (base de 1.000
  libros y actualización de 200, #7). ¿Qué arquitectura despliega? Se compara:
  - cuánta carga aguanta con un tiempo de respuesta garantizado, al crecer el número de máquinas;
  - cuánto tarda un libro nuevo en salir en las búsquedas (frescura);
  - cuánto cuesta en CPU, memoria y red, incluidas las copias de datos y los procesos de apoyo;
  - qué caídas aguanta sin cortar el servicio y sin perder datos.

  Además, lo propio de cada diseño (§3.1 y §3.2 del enunciado):
  - **A:** el coste de guardar copias completas y de publicar cada versión, frente a buscar en
    memoria local;
  - **B:** el efecto del acceso remoto (búsquedas de un trozo frente a búsquedas de los dos), de
    la replicación y del reparto de trozos. El reparto está apagado (#3): se justifica en el
    informe.

  **Hipótesis (H14):**
  - A busca más rápido y escala casi en línea recta, porque cada instancia tiene su copia. Gasta
    más memoria y muestra las actualizaciones más tarde: de unos 34 s a 2,5 min (#25).
  - B ve las actualizaciones en segundos o menos. Puede saturarse en `pc-1427`, donde se mezcla
    toda búsqueda, y nota la indexación en sus búsquedas, porque los dos usan las mismas bases.

  **Lo que cambiaría la decisión** (§4.3): que el catálogo crezca, porque A guarda el índice
  entero en cada instancia, o que se actualice más a menudo.
- **2. La carga.** Cada ejecución tiene cuatro fases en orden.

  | Fase | Qué pasa |
  |---|---|
  | 1. Carga de la base | Los 1.000 libros, sin búsquedas |
  | 2. Comprobación | Las consultas fijas contra su respuesta esperada (`control -check-queries`, #23). Si falla, la ejecución no vale |
  | 3. Día normal | Solo búsquedas, por escalones de clientes |
  | 4. Día de novedades | Búsquedas a ritmo fijo (25 clientes) mientras entra una tanda de la actualización |

  Las búsquedas son la mezcla del Stage 2 (H12): pesos de tráfico real, un 20 % de dos palabras,
  algunas sin resultados, filtros, y la semilla 2026, para que A y B reciban las mismas peticiones.
  Tiene dos cambios:
  - las franjas común, media y rara se recalibran con la frecuencia de cada palabra en la base de
    1.000 libros;
  - cada búsqueda lleva una etiqueta con el trozo de B que toca: el de abajo, el de arriba o los
    dos (el corte está en `lentement`, #3). En A sirve de control.
- **3. Las configuraciones.** Base y 3 configuraciones, iguales en A y B (§4.1). Una instancia de
  cada oficio por trabajadora. Ningún diseño pone límites de CPU ni de memoria a sus
  contenedores; lo que eso cambia entre A y B está en "Implementación, hilos y CPU de cada
  ejecución", abajo.

  | Config. | Trabajadoras | Instancias por oficio |
  |---|---|---|
  | Base | `pc-1416` | 1 |
  | C2 | + `pc-1415` | 2 en 2 máquinas |
  | C3 | + `pc-1423` | 3 en 3 máquinas |
  | C4 | + `pc-1424` | 4 en 4 máquinas |

  - Son máquinas físicas, no procesos: no hay escalado de procesos que etiquetar.
  - La capa de datos no cambia entre configuraciones y se informa aparte (§2.1):
    - **A:** 3 máquinas con base;
    - **B:** 5 máquinas con base, más los `mongos` y los servidores de configuración.
  - Se descarta una configuración de 2 instancias por máquina: el Stage 2 vio que no gana nada
    (H14), y no cabe en el tiempo de laboratorio.
- **4. Las medidas.** Cada una con su unidad, su inicio y su fin (§4.2).

  | Medida | Unidad | Empieza | Termina | Herramienta |
  |---|---|---|---|---|
  | Ingesta | libros guardados/s | se apuntan las tareas | el último libro tiene su marca `complete/<id>` (#14) | `control` |
  | Indexación | fichas/s, también libros/s | se reclama la primera tarea de indexar | se cierra la última | logs de tareas |
  | Publicación (solo A) | s y MB | termina la indexación | todas las instancias sirven la versión nueva | logs de búsqueda |
  | Búsqueda | búsquedas correctas/s; media, p95 y máximo en ms; % de errores y de tiempos agotados | empieza la medida del escalón | acaba (las subidas no cuentan) | k6 |
  | Frescura | s: mediana, p95 y máximo | se cierra la tarea de indexar el libro | todas las instancias listas lo devuelven bien | sonda nueva |
  | Recursos | % de CPU, MB de memoria y MB/s de red, por máquina y por contenedor, cada 3 s | — | — | muestreo |
  | Recuperación | s de corte y de vuelta; tareas reasignadas; libros perdidos, duplicados u obsoletos | la caída | todo listo y conciliado | punto 6 |

  - **Frescura:**
    - la sonda pregunta a cada instancia directamente, no a la pasarela ("from the eligible
      backends");
    - busca cada libro por su palabra de prueba (ver "Implementación, PR 1" abajo);
    - la tarea cerrada y la respuesta se cronometran con el reloj de la sonda, para que no entre el
      desfase entre máquinas.
  - **Recursos por contenedor:** separan el coste del buscador del de la base, `mongos`, Garage y
    Consul.
  - **Coherencia:** la ley de Little (clientes = búsquedas/s × tiempo de respuesta, H12).
  - **Para la decisión:**
    - la **capacidad con garantía**: el máximo de búsquedas/s con p95 ≤ 500 ms y menos de un 1 % de
      errores;
    - el **coste por capacidad**: CPU y memoria de todo el clúster entre esa capacidad.
  - **Con cada ejecución se guarda:** la etiqueta y el commit (#17), las versiones, la frecuencia
    de CPU de cada máquina (H13) y el desfase de los relojes.
- **5. Tiempos y repeticiones.**
  - **Clientes:** 1, 25, 100 y 200, en modelo cerrado y sin pausa (H12). Se ajustan con una prueba
    corta en el laboratorio antes de la S3: si con 200 no se satura, se sube.
  - **Escalones:** 10 s de subida y 30 s de medida (H12). Antes de cada configuración, 20 s de
    calentamiento que se descartan.
  - **Repeticiones:** 3 de la fase 3 en cada configuración (H13), con intervalo de confianza.
  - **Varios ordenadores:**
    - k6, la sonda y el lanzador de caídas corren en el sexto ordenador (#22), y se muestrea su
      CPU para saber que no es él quien se satura;
    - el muestreo corre en las cinco máquinas a la vez;
    - entre configuraciones se espera a que la pasarela haya sacado de su lista la trabajadora
      apagada.
  - **Cargar una vez y bajar de máquinas.** En cada diseño:
    - se despliega C4, se carga la base una vez y se comprueba;
    - se mide C4, luego C3, luego C2 y por último la base, apagando una trabajadora cada vez.
  - **Las tandas de la actualización.** Los 200 libros se reparten en 4 tandas de 35 (una por
    configuración, fase 4) y 3 de 20 (una por caída). Son las mismas tandas, en el mismo orden, en
    A y B.
    - **Diferencia inevitable (§4.1):** cada configuración indexa libros distintos. Por eso la
      indexación se compara en fichas/s.
  - **Presupuesto:** unos 12 min para desplegar y cargar, unos 12 min por configuración y unos 24 min
    de caídas. Son unos 85 min por diseño y unas 3 h para los dos, cambio de diseño incluido.
    **Corregido el 2026-12-09:** unos 16 min por bloque y ~4 h 48 min en total; ver "Ensayo del
    2026-12-09" al final de esta entrada.
  - **Cada bloque es un comando** del sexto ordenador. Sus resultados salen con `collect.sh` al
    acabar el bloque, no al final de la sesión.
  - **Si falta tiempo, este orden:**
    1. C2 y C4 de los dos diseños;
    2. F1;
    3. la base y C3;
    4. F2;
    5. F3.

    Lo que falte va a la sesión de reserva.
- **6. Las caídas.** Los tres escenarios se hacen en los dos diseños.

  | | Máquinas | A (límite 3, #26) | B (límite 2, #3) |
  |---|---|---|---|
  | F1 | `pc-1424` | dentro | dentro |
  | F2 | `pc-1424` + `pc-1416`, a la vez | dentro | dentro, en el límite |
  | F3 | `pc-1424` + `pc-1415` + `pc-1416` | dentro | prueba de límite: `rs1` sin mayoría |

  - **Qué se induce:** `docker kill` de los contenedores de la máquina, una parada brusca del
    proceso. Las tareas a medias se quedan sin soltar, así que se prueba que el lease caduque y
    otra trabajadora las retome.
    - La desconexión de red y el nodo vacío (#9) no forman parte de la comparación.
    - El tipo de caída se apunta en cada ejecución.
  - **Cada ejecución (~8 min):**
    1. 1 min de línea base sana, con 25 clientes buscando; la tanda de 20 libros entra 1 s antes
       de la caída, para que sus tareas de ingesta e indexado estén a medias cuando cae la
       máquina (ver "Implementación, la tanda justo antes de la caída");
    2. la caída en el segundo 60;
    3. las máquinas caídas juntas durante 2 min;
    4. la restauración (`node.sh`, y esperar a `status` sano);
    5. se mide cuándo la máquina recuperada vuelve a recibir trabajo.
  - **Quién lanza la caída:** una persona en cada máquina afectada, con un comando que apunta la
    hora exacta. No se depende del SSH.
  - **Antes de cada caída se escribe:** la línea base, el comportamiento esperado, el límite
    declarado y la restauración (§5). Salen de `docs/design_a.md` y `docs/design_b.md`.
  - **Disponibilidad (§5.2):**
    - aciertos, fallos, tiempos agotados y latencia, segundo a segundo, correlacionados con los
      cambios de readiness y de la lista de la pasarela;
    - cualquier periodo sin servicio se declara como tal.
  - **Integridad (§5.3):** cada libro confirmado antes y durante la caída tiene que estar:
    - en Garage, con su suma;
    - publicado en la base;
    - encontrable por su palabra de prueba.

    Se cuentan las tareas reintentadas, las perdidas y las duplicadas, y se distingue lo
    inaccesible un rato de lo perdido para siempre.
  - **Opcional:** la prueba de límite de B con `pc-1424` y `pc-1423` caídas (los servidores de
    configuración sin mayoría) se hace solo si sobra tiempo.
  - **Qué se espera ver, según las caídas del 2026-12-07** (S1 y S2):
    - **Salida del grupo de la pasarela a los ~5 s,** no en 0–2 s: `fault.sh kill` mata también el
      agente de Consul (#18). La pasarela reintenta lo que llegue en ese hueco.
    - **Tareas de las máquinas caídas, retomadas a los ~30 s** (lease, #16), con `attempt=2`; la
      carga tarda más de lo normal.
    - **Primarios:** F1 y F2 no matan ninguno (el de `boogle` es `pc-1427`; `pc-1424` y `pc-1416`
      son secundarios), así que no hay pausa de elección. En F3 cae `pc-1415`, primario de
      `boogle-rs1`, junto con `pc-1416`: ese trozo se queda sin mayoría y **la indexación del B se
      para toda la caída** (cada libro escribe en las dos mitades), mientras las búsquedas siguen
      leyendo de `pc-1427`. Es la prueba de límite declarada (#3).
    - **Al restaurar, un instante en el grupo antes de estar lista** (#18), absorbido por el
      reintento de la pasarela.
- **Lo que sale de aquí:**
  - las herramientas de E2: la mezcla recalibrada con etiquetas de trozo, la sonda de frescura, el
    muestreo por máquina y contenedor, el lanzador de caídas con su línea de tiempo y la
    conciliación;
  - el orquestador de bloques del sexto ordenador;
  - el guion del vídeo (P4).

- **Implementación, PR 1 (2026-12-04): el fichero de carga.**
  - `go run ./cmd/corpus workload` lee `corpus/search_vocabulary.txt` y escribe `corpus/workload.json`.
    El vocabulario son las 85 palabras y frases del Stage 2, con sus pesos (H12). `test/load/
    search_benchmark.js` lee ese fichero.
  - **Las franjas cambian mucho con 1.020 libros:** de las 14 palabras que el Stage 2 llamaba raras,
    solo 3 lo son ahora (`harpoon`, `vampire` y `guillotine`); `spaceship`, que no salía en ningún
    libro, sale en 9. Quedan 37 búsquedas comunes, 38 medias, 7 raras, 2 sin resultados y 1 de
    solo una palabra vacía.
  - **Etiqueta de trozo:** 30 búsquedas tocan solo el trozo de abajo, 45 solo el de arriba, 9 los
    dos y 1 ninguno.
  - **La palabra de prueba no es siempre exclusiva.** El libro 42962 de la actualización está en
    griego: el tokenizador solo guarda a-z, y no tiene ninguna palabra que no salga en otro libro.
    - La regla pasa a ser: la palabra del libro que menos libros tienen, como mucho 100, la más
      repetida en él.
    - La sonda comprueba que el libro está entre los resultados de esa palabra con `limit=100`,
      no que sea el único.
    - Antes de indexarse, el libro no puede aparecer, y después aparece: la medida es la misma.
    - Con esta regla, los 200 libros tienen palabra: 198 exclusivas, una compartida por 2 libros
      y otra por 5.
- **Implementación, PR 2 (2026-12-04): la sonda de frescura.**
  - **Qué hace.** `control -batch <tanda> -consul <url>` hace cuatro cosas:
    - lee la tanda de `workload.json`, que la imagen lleva en `/usr/share/boogle/workload.json`;
    - manda sus libros a la lista de tareas;
    - los sigue hasta que cada uno falla o lo devuelven todas las instancias listas;
    - se niega a empezar si algún libro ya está en la lista, porque sus tiempos no empezarían en
      el envío.
  - **Cada 250 ms:**
    - lee en qué paso va cada libro;
    - pide a Consul las instancias de `boogle-search` que pasan su comprobación
      (`/v1/health/service/boogle-search?passing=1`), el mismo conjunto al que enruta la pasarela;
    - pregunta a cada una directamente, sin pasar por la pasarela.
  - **Límite de preguntas:**
    - como mucho 4 por instancia y vuelta, empezando por el libro indexado hace más tiempo;
    - tras un acierto, en la vuelta siguiente se le pregunta por todos sus pendientes;
    - si una instancia falla, no se le pregunta más en esa vuelta.
  - **Un solo reloj, el de `control`:**
    - "visible en una instancia" es la hora a la que salió la pregunta que devolvió el libro;
    - "visible en todas" es la última de esas horas entre las instancias listas en ese momento;
    - el inicio del indexado es la vuelta en que se ve la tarea reclamada. Si la tarea empezó y
      acabó entre dos vueltas, es la hora en que se ve hecha menos lo que duró.
  - **Resolución: una vuelta (250 ms).** Una frescura menor sale como unos pocos milisegundos.
  - **Ritmos:**
    - la ingesta, en libros/s, se cuenta desde el envío hasta el último libro descargado;
    - el indexado, en postings/s, se cuenta desde el primer indexado empezado hasta el último
      terminado;
    - `workload.json` lleva las postings de cada libro (la actualización suma 1.144.235).
  - **Lo que escribe en el log:**
    - una línea por libro e instancia cuando lo ve;
    - una línea por libro al final (`book timings`);
    - el resumen de la tanda (`batch finished`): mediana, p95 y máximo de la frescura, los dos
      ritmos, los libros nunca vistos y las preguntas de prueba con sus fallos.
  - **Probada en el portátil** con el stack local (2 buscadores) y k6 con 25 clientes, usando la
    tanda `scaling-1`:
    - los 35 libros se descargaron, se indexaron y los devolvieron las dos instancias, sin fallos;
    - hubo 70 preguntas de prueba, ninguna fallida;
    - ahí el buscador lee de la misma base que el indexador, así que cada libro sale en la primera
      pregunta, por debajo de la resolución.
    - La prueba contra los dos diseños va en el ensayo de E4.
- **Implementación, PR 3 (2026-12-04): el muestreo de recursos.**
  - **Dónde corre.** Cada máquina tiene un servicio `sampler` en `compose.worker.yml` y
    `compose.infra.yml`:
    - `node.sh up` lo arranca solo, así que nadie tiene que acordarse;
    - usa la imagen `docker:29-cli`, que va en el paquete, y el script
      `deploy/sampler/sample.sh`;
    - lleva la red del anfitrión y el socket de Docker en solo lectura.
  - **Qué apunta, cada 3 s,** en `dist/samples/samples-<máquina>-<minuto UTC>.csv`, una fila por
    máquina y una por contenedor:
    - la CPU en núcleos (1,0 es un núcleo entero);
    - la memoria en uso y su límite, en MB;
    - la red y el disco acumulados, en MB. Los MB/s salen restando dos filas, así que una muestra
      que se retrase no pierde tráfico;
    - en la fila de la máquina, los MHz medios de sus núcleos (H13).
  - **Al arrancar** escribe `meta-<máquina>.txt`: el modelo de CPU, los núcleos, la RAM, el kernel
    y la versión de Docker.
  - **Cómo sale del laboratorio.** `collect.sh send` junta los minutos ya cerrados en `samples.csv`,
    los borra de `dist/samples/` y copia el `meta` como `sampler-meta.txt`. Así cada bloque se
    lleva solo lo suyo, sin repetir. Cortar las ventanas y sacar las medias va en el PR 5.
  - **Límites:**
    - `docker stats` redondea la red y el disco de cada contenedor a 3–4 cifras: sirven para
      ventanas largas. La red de la máquina sale de `/proc/net/dev` y es exacta (todas las
      interfaces menos `lo` y las de Docker);
    - el muestreo gasta algo de CPU en Docker cada 3 s. Es igual en A y B, y el contenedor
      `sampler` sale en sus propias filas, así que su coste queda medido;
    - la hora es la del reloj de cada máquina; `node.sh status` mide el desfase;
    - en el ensayo de una sola máquina, cada `sampler` ve todos los contenedores del ordenador.
  - **Lo que queda para otros PR:**
    - `fault.sh` (PR 4) deja vivo el `sampler` al tumbar una máquina, para verla durante la caída;
    - el sexto ordenador tendrá el mismo servicio cuando E3 le dé su tipo de máquina.
  - **Descartado:** Prometheus con cAdvisor y node-exporter. Son más imágenes y más piezas para
    montar en el laboratorio, cuando lo único que hace falta es guardar unos CSV.
- **Implementación, PR 4a (2026-12-04): el lanzador de caídas.** El PR 4 se parte en dos: 4a,
  `fault.sh`, y 4b, la conciliación (`control -reconcile`).
  - **Quién lo lanza.** Una persona en cada máquina que cae, sin SSH:
    - `scripts/fault.sh kill <run_id> <máquina> --at HH:MM:SS` espera a ese segundo UTC de hoy y
      hace `docker kill` (SIGKILL) a todos los contenedores del proyecto `boogle-<máquina>`;
    - el `sampler` no se mata, así se sigue midiendo la máquina durante la caída;
    - con la misma hora en dos o tres máquinas, caen a la vez (F2, F3).
  - **Docker no levanta solo un contenedor matado,** aunque tenga `restart: unless-stopped`
    (comprobado: queda en `Exited (137)` sin reinicios). La caída dura lo que se decida.
  - **La restauración.** `scripts/fault.sh restore <run_id> <máquina>` (con `--at` desde el PR 5a) arranca los contenedores
    que mató y espera a que estén en marcha y pasen su comprobación de salud, como mucho 180 s.
    - Es lo mismo que haría `node.sh up` sin cambios de configuración, pero solo con lo matado y
      midiendo cuándo queda sano.
    - Si la máquina se reinició, se usa `node.sh up`.
  - **Lo que apunta.** Escribe en `results/<run_id>/fault-<máquina>.txt`, en UTC al milisegundo:
    - la hora prevista;
    - el inicio y el fin del `kill`, los contenedores matados y los que se dejaron;
    - el inicio de la restauración y la hora en que quedó sana, o la hora en que se rindió.

    `collect.sh send` ya se lleva ese fichero.
  - **Probado en el portátil** con un proyecto falso de tres contenedores:
    - el `kill` empezó entre 82 y 94 ms después del segundo previsto; es lo que tarda Git Bash en
      arrancar procesos, y en Linux serán milisegundos. Las horas que cuentan son las apuntadas;
    - la restauración esperó a la comprobación de salud y falló limpiamente al agotar el tiempo;
    - con una máquina equivocada no hay nada que matar y el script se para.
  - **Lo que queda para el PR 5:** unir en una línea de tiempo estas horas, los cambios de
    instancias listas que apunta la sonda y k6 segundo a segundo.
- **Implementación, PR 4b (2026-12-04): la conciliación de integridad.**
  - **Qué compara.** `control -reconcile` lee todas las tareas de ingesta e indexado y revisa cada
    libro, 8 a la vez:
    - **ingesta hecha** → el libro está en Garage, cuadra con su marca y su cabecera y su cuerpo
      tienen la huella SHA-256 del espejo. `corpus workload` añade a `workload.json` las huellas de
      los 1.220 libros, sacadas del espejo y no del clúster;
    - **indexado hecho** → `GET /books/{id}` lo publica y, en los libros de la actualización, cada
      instancia lista lo devuelve por su palabra de prueba.
  - **Clases**, de más a menos grave; cada libro se queda con la peor que encuentre:
    - `lost`: la ingesta se dio por hecha y Garage no lo tiene;
    - `corrupt`: no cuadra con su marca o con el corpus;
    - `unpublished`: el indexado se dio por hecho y la búsqueda no lo publica;
    - `not_visible`: publicado, pero una instancia lista no lo devuelve;
    - `inaccessible`: no se pudo llegar a Garage, a la búsqueda o a Consul, así que no se concluye;
    - `failed`: la tarea falló en todos sus intentos;
    - `in_progress`: aún no confirmado;
    - `intact`.
    - Desde el 2026-12-05 hay dos más, `duplicated` y `stale`: ver "Implementación, trabajo
      duplicado y obsoleto" abajo.
  - **Inaccesible o perdido.** Lanzada durante la caída dice qué está inaccesible; lanzada tras la
    restauración, qué se perdió de verdad (§5.3).
  - **Además lista:**
    - las tareas con más de un intento, con su dueña: quién retomó el trabajo;
    - los libros de Garage que no están en la lista de tareas;
    - los libros confirmados sin huella esperada;
    - la versión de índice con la que respondió cada instancia (Diseño A).
  - **Termina con error** si hay algo `lost`, `corrupt`, `unpublished` o `not_visible`.
  - **Puertos nuevos:** `TaskLedger` (`mongodb.TaskQueue.BookTasks`) y `StoredBookReader`
    (`objectstore.Store`, sin cambios salvo que su error de suma ahora envuelve
    `models.ErrBookCorrupt`). La búsqueda directa a una instancia devuelve ahora la respuesta
    entera, para leer la versión de índice.
  - **Probada en el portátil** contra el stack local, solo leyendo, en 1,8 s:
    - de 1.057 libros en la lista, 1.056 están intactos. Sus huellas en Garage son las del
      espejo, lo que confirma que la ingesta guarda lo mismo que el corpus;
    - el libro 1 sale `lost`: sus tareas dicen "hecha por `node-test`", el nombre que usan las
      pruebas de Go, pero ni Garage ni la búsqueda lo tienen. Es un resto del incidente de las
      pruebas del 2026-12-04 (#3);
    - salen 12 objetos de Garage fuera de la lista, también restos de pruebas;
    - con Garage inalcanzable, los 1.056 pasan a `inaccessible`, no a `lost`.
- **Implementación, PR 5a (2026-12-04): el director de bloques.** El PR 5 se parte en dos: 5a,
  `scripts/block.sh`, que lanza cada bloque, y 5b, la línea de tiempo y el resumen de cada
  ejecución, que se sacan en el portátil.
  - **Dónde corre.** En la máquina desde la que se lanza la carga, y que puede ejecutar `control`
    (`node.sh control`). Hoy esa es la de infraestructura. Cuando E3 dé tipo al sexto ordenador,
    tendrá su propio cliente de Consul y podrá ejecutar `control` como cualquier otra máquina, sin
    cambiar `block.sh`.
  - **`block.sh scaling <run_id> <máquina> <tanda>`**, en orden:
    - 20 s de calentamiento, que se descartan;
    - 3 repeticiones de k6 con 1, 25, 100 y 200 clientes;
    - la fase 4: k6 fijo a 25 clientes mientras `control -batch` mete la tanda. Cuando todos los
      libros se ven, para k6 por su API (puerto 6565).
  - **`block.sh fault <run_id> <máquina> <tanda> <máquinas caídas>`:**
    - fija el segundo 0, 120 s más tarde, y escribe para cada máquina caída su comando:
      `fault.sh kill … --at <s. 60> && fault.sh restore … --at <s. 180>`. `restore` acepta ahora
      `--at`, para que dos o tres máquinas vuelvan a la vez;
    - k6 mantiene 25 clientes desde 30 s antes del segundo 0 hasta el 480;
    - la tanda entra en el segundo 0;
    - `control -reconcile` corre en el segundo 150, con las máquinas caídas, y otra vez al acabar.
  - **Lo que deja** en `results/<run_id>/`, que no puede tener ya un bloque:
    - `block.txt`, con los ajustes y la hora UTC, al milisegundo, de cada paso y de su código de
      salida;
    - por cada paso de k6, sus informes (`k6-<paso>.txt/.json/.csv/_shards.csv`);
    - `k6-<paso>-raw.csv.gz` en los tramos a ritmo fijo: la duración, el estado y el error de cada
      petición, más el número de clientes, en milisegundos. Es lo que permite contar por segundo
      los aciertos, fallos y tiempos agotados (§5.2). De las 19 métricas por petición de k6 se
      guardan esas dos: así un bloque de caída de 8 min ocupa unos 2 MB en vez de unos 25;
    - `control-<paso>.txt`, la salida de cada `control`.

    Al final llama a `collect.sh send`.
  - **Cambios en otras herramientas:**
    - `control -batch` admite `-hold`: sigue apuntando los cambios de instancias listas hasta ese
      tiempo desde el envío, aunque ya se vean todos los libros. El resumen añade `settled_at`;
    - la pasarela apunta los cambios de su lista al milisegundo. El `date` de busybox no da
      milisegundos, así que se leen con `adjtimex`;
    - k6 calcula las búsquedas/s con el tiempo que de verdad duró cada escalón. Antes usaba el
      previsto, y al parar k6 antes salían 8,5 búsquedas/s en vez de unas 270;
    - `compose.local-mirror.yml` vuelve a pasar `-consul` y `-advertise` a la ingesta.
  - **k6** corre nativo si está instalado. Si no, en la imagen `grafana/k6:2.4.0`, que el paquete
    tendrá que llevar al sexto ordenador (E3).
  - **Probado en el portátil** contra el stack local, con permiso de Tomás, usando las tandas
    `scaling-2` y `fault-1` (55 libros más):
    - **bloque de escala** (acortado: 1 repetición, 1 y 25 clientes): los 35 libros se ingieren e
      indexan y los devuelven las dos instancias. k6 a 25 clientes, sin errores, con un p95 de
      143 ms, y se para él solo al acabar la tanda;
    - **bloque de caída** (acortado a 180 s; `search-2` matado a mano en el segundo 30 y arrancado
      en el 90):
      - la sonda vio la instancia salir de la lista 2,5 s después de matarla y volver 1,7 s
        después de arrancarla. La pasarela coincide;
      - k6 dio 0 errores en todo el bloque, unas 300 búsquedas/s: la pasarela reintenta en la
        instancia que queda;
      - las dos conciliaciones dieron 1.111 libros intactos y solo el libro 1 `lost`, el resto de
        pruebas ya conocido.
  - **Límites:**
    - la tanda se envía unos 2 s después del segundo 0, lo que tarda en arrancar el contenedor de
      `control`. Cuenta la hora de su log (`batch submitted`);
    - en el portátil la caída fue un solo contenedor. Las caídas de máquinas enteras se prueban en
      el ensayo de E4;
    - la máquina recuperada solo recibe tareas otra vez si queda trabajo tras restaurarla. Con 20
      libros que entran en el segundo 0, puede que no quede ninguno.
- **Implementación, PR 5b (2026-12-04): la película y el resumen de las caídas.** El 5 queda en
  tres: 5a (`block.sh`), 5b (esto) y 5c (el resumen de escala y los recursos).
  - **Qué es.** `go run ./cmd/runreport results/<run_id>` corre en el portátil, después de
    `collect.sh accept`. Usa solo la biblioteca estándar; la lógica está en `internal/runreport`,
    en funciones probadas.
  - **Lo que lee:**
    - de la carpeta con `block.txt`: el propio `block.txt`, los `control-<paso>.txt` y los
      `k6-*-raw.csv.gz`;
    - de cualquier carpeta de máquina: los `fault-*.txt` y el log de la pasarela (`*nginx*.txt`);
    - un `clocks.txt` opcional.
  - **Los relojes.** `block.txt`, k6 y la sonda usan el reloj de la máquina que lanza el bloque; los
    `fault-*.txt` y la pasarela, el de la suya. `clocks.txt` dice, en una línea por máquina, cuántos
    ms va adelantado su reloj (`<máquina> <ms>`), y se corrigen sus horas. Si falta la de una
    máquina, se toma 0 y el resumen lo dice. Se rellena con lo que se apunte del paso 6 del RUNBOOK
    o con el `offset_ms` de `node.sh status` en el B.
  - **`timeline.csv`**, una fila por segundo desde el segundo 0:
    - las búsquedas, las respondidas, las fallidas y los tiempos agotados (código 1050 de k6);
    - la mediana, el p95 y el máximo de las respondidas;
    - los clientes, las instancias listas según la sonda y las de la lista de la pasarela, con su
      último valor conocido;
    - lo que pasó en ese segundo: caída, restauración, sana, tanda enviada y vista en todas,
      cambios de la sonda y de la pasarela, y el inicio de cada `control`.
  - **`summary.md`:**
    - el bloque y sus pasos, con su hora y su código de salida;
    - **la caída** de cada máquina: la hora prevista y la real, los contenedores, la restauración,
      cuándo quedó sana y cuánto estuvo caída;
    - **disponibilidad (§5.2)** en cuatro ventanas: antes, caída (desde el primer `kill`),
      recuperándose (desde la primera restauración) y después (desde que la última quedó sana).
      En cada una, las respondidas por segundo, los errores, los tiempos agotados y la latencia.
      Además, los segundos sin ninguna respuesta con k6 enviando, que son un corte, y los segundos
      con algún fallo;
    - **readiness y enrutado (§3.3):** el tamaño de las instancias listas y de la lista de la
      pasarela antes y durante la caída, y cuánto tardaron en sacar la primera y todas las máquinas
      caídas y en volver a meterlas, desde el `kill` y desde que la última quedó sana. Se cuentan
      tamaños, no nombres, porque la sonda nombra instancias y la pasarela direcciones;
    - **integridad (§5.3):** las clases de las dos conciliaciones lado a lado, las tareas
      reintentadas con su dueña y los libros no intactos;
    - **la tanda:** cuándo se envió, cuándo la vieron todas y su frescura;
    - los errores con los que paró cada `control`.
  - **Probado** con pruebas de cada lector y de la película, y sobre el bloque de caída del portátil
    del PR 5a, al que se añadieron a mano el `fault-search-2.txt` con las horas reales y el log de la
    pasarela. Salió el `kill` en el segundo 30,1; la pasarela sacó la instancia 1,9 s después y la
    sonda 2,5 s después; 0 fallos en las cuatro ventanas; y la vuelta en el segundo 92.
  - **Límites:**
    - en la imagen vieja de la pasarela, sus horas van en segundos enteros; la del PR 5a, en ms;
    - con dos o tres máquinas caídas, «primera» y «todas» se miden por tamaño de la lista, sin
      decir cuál salió primero;
    - en un bloque de escala, la película cubre solo la fase 4, la única con k6 en bruto. Los
      escalones van en el 5c.
- **Implementación, PR 5c (2026-12-04): el resumen de escala y los recursos.** Cierra el 5 y, con
  él, E2.
  - **Lo que lee de más** `cmd/runreport`: los `k6-<paso>.json` de la carpeta con `block.txt` y el
    `samples.csv` de cada carpeta de máquina. Las horas de las muestras se corrigen con `clocks.txt`,
    como las de las caídas.
  - **Cada escalón** se junta entre repeticiones. Su ventana de carga sostenida se saca del propio
    informe de k6: empieza en `setup_data.startedAt` más las subidas y mantenimientos anteriores.
  - **En `summary.md`, «Scaling levels (§4.2)», por nivel de clientes:**
    - la media de las repeticiones ± la mitad de su intervalo del 95 % (t de Student, n−1 grados),
      para búsquedas/s, tiempo medio y p95;
    - el máximo de los máximos y la tasa media de errores;
    - la ley de Little (búsquedas/s × tiempo medio / clientes), que debe salir cerca de 1;
    - si cumple la garantía: p95 medio ≤ el objetivo de k6 (500 ms) y menos del 1 % de errores.
  - **Capacidad con garantía:** el nivel con más búsquedas/s de los que la cumplen. **Coste por
    capacidad:** los núcleos y la memoria que usó el clúster en ese nivel, por cada 1.000
    búsquedas/s.
  - **Latencia por trozo del Diseño B**, juntando las repeticiones; en el A sirve de control.
  - **Recursos (§4.2):** CPU, memoria y red del clúster entero y de cada ordenador, por nivel (o por
    ventana en un bloque de caída) y en la tanda de actualización. Se suman las filas `host` de los
    ordenadores. Si `block.txt` dice `machine_kind loadgen`, el generador de carga sale aparte, para
    ver que no fue el cuello de botella. La red sale de la diferencia de los contadores acumulados.
    La primera fila de cada ordenador no tiene CPU (no hay lectura anterior) y no cuenta en la media.
  - **`resources.csv`**: cada ordenador y contenedor en cada ventana de cada repetición.
  - **`block.sh`** apunta en `block.txt` el tipo de la máquina (`machine_kind`) y el diseño
    (`design`), según `node.sh env`; `unknown` si la máquina no está en el fichero de clúster.
  - **Probado** con pruebas de cada cálculo y de `cmd/runreport` entero, y con un bloque de escala
    corto en el portátil (niveles 1 y 25, 2 repeticiones de 15 s, con el muestreador en marcha;
    la base común, con la búsqueda leyendo de MongoDB, ni A ni B). Salieron, a 25 clientes, 300 ± 66 búsquedas/s con p95 de 128 ± 26 ms, Little 0,99 en
    los dos niveles, y 24 de los 28 núcleos del portátil en uso, casi todos de MongoDB (22,7). La
    suma de los contenedores (23,5) cuadra con la del ordenador. Su coste por capacidad no vale como
    dato, porque en el portátil k6, la pasarela y la base comparten ordenador.
  - **Límites:**
    - el intervalo usa n = 3 repeticiones: es ancho, y así se dice;
    - la capacidad se busca solo entre los niveles medidos (1, 25, 100 y 200): es una cota, no el
      máximo exacto;
    - el muestreo es cada 3 s, así que una ventana de 30 s tiene unas 10 muestras por ordenador.

- **Implementación, E4a (2026-12-05): apagar solo la trabajadora entre configuraciones.** Al
  preparar la S3 salió un hueco: para bajar de C4 a C3, C2 y la base se apaga una trabajadora cada
  vez. Pero `pc-1424` y `pc-1423` tienen un miembro de MongoDB (en el B, todas), y `node.sh down`
  lo apagaría también. Se mediría otra capa de datos.
  - **`node.sh pause <máquina>`** para solo el contenedor `worker`. MongoDB, el agente de Consul y
    el `sampler` siguen. Espera a que el agente local ya no tenga servicios: la trabajadora se da de
    baja al pararse y la pasarela la saca de su lista en cuanto Consul lo dice.
  - **`node.sh resume <máquina>`** la arranca y espera a que pasen todos los checks de Consul de la
    máquina. En el A eso incluye tener el índice cargado.
  - Esperan como mucho `PAUSE_TIMEOUT_S` (120 s). Solo valen en una trabajadora.
  - **Los ficheros de una sola máquina** pasan a la disposición del laboratorio, con su sexto
    ordenador: `single-host.example.hosts` (A, con `DESIGN=a`, cuatro trabajadoras y `lg`) y
    `single-host-b.example.hosts` (B, con `b-lg`, sin `MIRROR_URL`).
  - **Probado en el portátil**, con el A de una sola máquina y la línea `loadgen`:
    - todo arrancó con `node.sh`, el `loadgen` incluido, y Consul vio las seis máquinas;
    - `control` lanzado desde el `loadgen` cargó los 20 libros de prueba desde su espejo y dio 29
      de 29 respuestas correctas por la pasarela;
    - `pause` de `w4` y de `w2` tardó 4,7 s cada una. La lista de la pasarela bajó de 4 a 2, el
      MongoDB de `w2` siguió como secundario y las respuestas siguieron 29 de 29;
    - `resume` tardó unos 8 s, con el índice cargado, y la lista volvió a 4;
    - repetir `pause` no falla, y `resume` en el `loadgen` se rechaza.

- **Implementación, E4b (2026-12-05): la S3 en `RUNBOOK.md`.** Sección "Fifth lab session
  (2026-12-10): the experiments", para Alejandro y Carlos.
  - **Qué recoge:**
    - las máquinas con su tipo en cada diseño y en `fetch.sh` (`pc-1415` y `pc-1416` bajan
      `worker,data`, para tener ya la imagen de MongoDB en el B);
    - las configuraciones con la máquina que se pausa y su tanda, y las caídas con su límite;
    - los nombres de ejecución: `lab-2026-12-10-<a|b>-<load|c4|c3|c2|base|f1|f2|f3>`;
    - el presupuesto y el orden si falta tiempo (de este mismo #28).
  - **Por diseño:** arrancar, comprobar, la carga de la base con su comprobación (29 de 29 o se
    para), C4 → C3 → C2 → base con `node.sh pause` entre bloques, `resume` de las tres, y F1–F3
    con el comando que imprime `block.sh` para cada máquina caída.
  - **Cada terminal fija `M`, `LG` y `F`** una vez, para que los comandos se copien sin editar.
  - **Tras cada bloque se espera un minuto antes de `collect.sh send`.** El `sampler` solo envía
    minutos cerrados: sin esperar, los recursos del final del bloque caerían en la ejecución
    siguiente.
  - **Después, en el portátil:** `clocks.txt` a partir de `chronyc` (el adelanto de cada máquina
    respecto al sexto ordenador), `runreport` y un README por ejecución.
  - **Sin probar aún:** se ensaya entera en el portátil en E4c, y lo que falle se corrige allí.
- **Implementación, E4c (2026-12-05): el ensayo en el portátil.** Los dos diseños, con los ficheros
  de una sola máquina: carga de la base (29 de 29), C4, C3 con `pause`, `resume` y F1, con niveles
  cortos (`LEVELS=1,25`, una repetición). Integridad perfecta en los dos F1 (1110 libros, ninguno
  perdido). Hallazgos, uno por PR:
  - **la vuelta de una máquina en el Diseño A** daba unos segundos de `500`: arreglado en #18
    ("Ampliación").
  - **las muestras del sexto ordenador:** `block.sh` envía sus resultados en cuanto acaba el bloque,
    con el último minuto aún abierto, así que sus muestras de ese minuto se quedaban atrás. El
    RUNBOOK manda enviar desde los seis tras esperar el minuto; el segundo envío del sexto añade
    esas muestras a la misma carpeta (comprobado);
  - **una sola carpeta `results/` para todas las máquinas** en el ensayo de un ordenador: cada una
    enviaba también los ficheros de las demás y `runreport` encontraba varios `block.txt`.
    `collect.sh send` envía ahora solo lo suyo: `fault-<máquina>.txt` desde esa máquina, y los del
    bloque (`block.txt`, `k6-*`, `control-*`) desde la que nombra `block.txt`. En el laboratorio
    no cambia nada;
  - **avisos en el RUNBOOK:** el `Exit 103` del paso `k6 update` es normal (`block.sh` para k6 por
    su API), y k6 puede tardar minutos en escribir sus informes al acabar (hasta 4 min en el
    portátil, con 1,5 millones de búsquedas).

  Lo propio de un solo ordenador no se arregla: las sumas de CPU y memoria cuentan el mismo
  ordenador una vez por máquina, y unas pocas búsquedas fallan con `dial: i/o timeout` de Docker
  Desktop. Los resultados del ensayo no se suben: no cuentan como hosts distintos (§2.1).
- **Implementación, la tanda justo antes de la caída (2026-12-05).** Sale de la revisión completa
  del 2026-12-05.
  - **El problema:** la tanda de 20 libros entraba en el segundo 0 y en el laboratorio se ingiere
    e indexa en 1–2 s (387 ms por libro de ingesta, 1,155 s de indexado). A la caída, en el
    segundo 60, ya no quedaba ninguna tarea a medias. En el ensayo E4c los dos F1 dieron
    `retried_tasks=0`. Así no se cumple el enunciado:
    - §5.1 pide las caídas "mientras" la ingesta y el indexado están activos;
    - §4.2 pide ver cómo otra trabajadora retoma las tareas;
    - §5.3 pide contar cómo se reintentaron las tareas sin confirmar.
  - **El cambio:** `block.sh` tiene un ajuste nuevo, `BATCH_LEAD_S` (1 s por defecto). La tanda
    se envía en el segundo `KILL_AT_S − BATCH_LEAD_S` (el 59), y su sonda sigue hasta el
    `WINDOW_S` como antes. El primer minuto queda como línea base sana, solo con búsquedas. Se
    aplica igual en A y B.
  - **`control -batch -submit-at <hora UTC>`:** `control` arranca en el segundo 0 y espera él
    mismo a esa hora para enviar la tanda.
    - Hace falta porque arrancar su contenedor cuesta unos 2–3 s ("Límites" del PR 5a).
    - En la primera prueba, lanzado en el segundo 59, envió la tanda 1,9 s **después** de la
      caída, y no hubo traspaso.
    - Si la hora ya ha pasado al arrancar, envía en el acto y lo avisa en su log.
  - **Por qué 1 s:** en 1 s cada trabajadora ya ha reclamado tareas de ingesta y no ha acabado la
    tanda. Así la máquina cae con tareas suyas sin confirmar. Su lease de 30 s caduca y otra
    trabajadora las retoma.
  - **El aviso:** si la conciliación final no encuentra ninguna tarea reintentada, no se observó
    el traspaso, y la ejecución se repite como `<run_id>-2` (`RUNBOOK.md`).
    - `block.sh` lo escribe al acabar el bloque, para verlo en el laboratorio.
    - El `summary.md` de `runreport` lo repite en la sección de integridad.
    - La tabla de tareas reintentadas ya muestra su dueña final.
  - **Límite:** la máquina restaurada en el segundo 180 no vuelve a recibir tareas, porque la
    tanda ya ha acabado. Su vuelta se mide en las búsquedas (readiness y lista de la pasarela).
- **Implementación, trabajo duplicado y obsoleto (2026-12-05).** Sale de la revisión completa del
  2026-12-05: §5.3 pide "identify missing, duplicated, or stale work", y la conciliación solo
  contaba lo perdido.
  - **El problema con lo obsoleto:** en el Diseño A un libro indexado después de exportar el
    último snapshot no sale en la búsqueda hasta el siguiente. La conciliación lo contaba como
    `unpublished` o `not_visible`, que son fallos. En el ensayo con la tanda justo antes de la
    caída, la conciliación durante la caída dio 17 `unpublished` en A. No estaban perdidos, solo
    esperaban snapshot: así no se distingue "va con retraso" de "se ha perdido".
  - **`duplicated`** (cuenta como fallo, entre `corrupt` y `unpublished`):
    - para los libros de la actualización, `workload.json` ya trae cuántos postings da el corpus
      a cada uno (`probes[].postings`, del índice de referencia). La conciliación cuenta los del
      libro en la `postings_v<n>` publicada de MongoDB (puerto nuevo `PostingCounter`,
      `mongodb.BookPostingCounter`). Vale igual para A y B: los dos indexan en MongoDB;
    - más postings de los esperados → `duplicated`; menos → `corrupt` ("index incomplete");
    - una instancia que devuelve el mismo libro dos veces en una respuesta → `duplicated`;
    - por diseño no debería salir nunca: el índice único `(term, book_id)` y el borrar y
      reescribir del indexador lo impiden. Ahora se mide tras cada caída en vez de suponerlo.
  - **`stale`** (no cuenta como fallo, entre `inaccessible` y `failed`):
    - la conciliación lee al empezar el puntero de snapshots (`index_snapshots`);
    - un libro que la búsqueda no publica o que una instancia no devuelve es `stale`, y no
      `unpublished` o `not_visible`, si su indexado acabó después de empezar la exportación del
      snapshot publicado (las dos horas son de MongoDB, `$$NOW`), o si la instancia respondió con
      un snapshot más viejo que el publicado (`X-Index-Version`);
    - si no se puede leer el puntero, el libro queda `inaccessible`: no se concluye nada;
    - solo aplica al A. El B lee MongoDB en vivo, no tiene snapshots (puntero vacío) y nunca da
      `stale`. Es una diferencia real entre diseños, no un hueco de la medida;
    - un `stale` en `reconcile-after` significa que la ejecución no se asentó: el `summary.md`
      lo avisa.
  - **La salida:** dos columnas más en el log (`duplicated`, `stale`) y `published_snapshot`, y dos
    filas más en la tabla de integridad de `runreport`.
  - **Límites:**
    - el recuento de postings solo cubre los libros de la actualización, los únicos con un
      número esperado en `workload.json`. Son los que se escriben durante las caídas;
    - `GET /books/{id}` pasa por la pasarela y de su respuesta no se lee la versión. Si la
      contesta una instancia con un snapshot viejo, el libro solo sale `stale` por la regla de la
      hora de exportación;
    - las respuestas obsoletas que ve k6 (§5.2) no se cuentan aquí: k6 no guarda la versión de
      cada respuesta. Las cuenta `runreport` desde el log de la pasarela ("Implementación,
      reintentos y respuestas obsoletas de la pasarela", abajo).
  - **Probado en el portátil** con un F1 corto en una sola máquina (`KILL_AT_S=20`, `DURING_AT_S=50`,
    `RESTORE_AT_S=70`, `WINDOW_S=150`), despliegue nuevo con smoke y base:
    - **A** (`test-a-f1-dupstale`): durante la caída, 16 `stale` (indexados después de empezar la
      exportación del snapshot 2), 4 `in_progress`, 0 `duplicated` y ningún fallo. Antes esos 16
      habrían salido `unpublished`. Tras la restauración, 1.040 de 1.040 intactos con el snapshot
      4 y 6 tareas de indexado retomadas;
    - **B** (`test-b-f1-dupstale`): durante la caída, 0 `stale` (`published_snapshot=0`), 2
      `in_progress`, 0 `duplicated`. Después, 1.040 de 1.040 intactos y 5 tareas retomadas;
    - en los dos, los 20 libros de la tanda tienen en MongoDB exactamente los postings que da el
      corpus: el recuento esperado y el del indexador cuadran.
- **Implementación, hilos y CPU de cada ejecución (2026-12-05).** Sale de la revisión completa del
  2026-12-05, puntos 6 y 7.
  - **Hilos (§2.1).** El enunciado pide dar por separado las máquinas, las instancias y los
    hilos internos. Hasta ahora los hilos solo estaban en el README y no quedaban apuntados en
    cada ejecución.
    - Cada trabajadora escribe al arrancar una línea `[WORKER] concurrency` con:
      - `node` y `roles`;
      - `ingest_workers` (`-workers`, bucles que reclaman tareas de ingesta, 8 por defecto);
      - `max_concurrent_updates` (libros indexados a la vez, 8 por defecto);
      - `gomaxprocs` y `num_cpu`, leídos del runtime de Go en esa máquina.
    - `collect.sh send` ya se lleva los logs de cada contenedor. `runreport` lee la última línea de
      cada trabajadora y añade a `summary.md` la tabla "Threads per worker (§2.1)". Si no la
      encuentra, dice "Not recorded" y no inventa nada.
    - Las búsquedas no tienen un número fijo de hilos: cada petición va en su goroutine.
  - **CPU (§4.1).** El punto 3 decía "los mismos límites de CPU en los dos diseños", pero ningún
    compose pone límites. Se corrige: ningún diseño los tiene. Cada proceso usa la máquina entera,
    como en el Stage 2.
    - Eso deja una diferencia inevitable entre A y B, que va al informe. En el laboratorio
      (`lab.hosts`, `lab-b.hosts`) cada máquina de trabajadora corre, además de la trabajadora y
      su agente de Consul:

      | Máquina | Diseño A | Diseño B |
      |---|---|---|
      | `pc-1424`, `pc-1423` | `mongod` de `rs0` | `mongod` de `rs0`, config server, `mongos` |
      | `pc-1415`, `pc-1416` | nada más | `mongod` de `rs1`, `mongos` |

    - No se iguala poniendo límites: el reparto de CPU entre la trabajadora y MongoDB es parte de
      lo que cuesta cada diseño (§4.2, "including the cost of data replicas and supporting
      processes"). Se mide con el muestreo por contenedor (PR 3) y se cuenta en el informe.
- **Implementación, reintentos y respuestas obsoletas de la pasarela (2026-12-05).** Sale de la
  revisión completa del 2026-12-05, punto 10. El §5.2 pide apuntar "retries, stale or incomplete
  responses".
  - **El problema:** la pasarela reintenta en otra instancia una búsqueda que falla por error de
    conexión, tiempo agotado o un 503 (`proxy_next_upstream`, 2 intentos). Si el segundo intento
    responde bien, k6 la cuenta como respondida y el reintento no se veía en ningún sitio.
  - **De dónde sale:** `runreport` lee ahora también las líneas de petición del log de nginx, que
    ya estaba en los resultados (`log_format gateway`):
    - **reintentada:** `upstream=` tiene más de una dirección. La primera es la instancia que
      falló;
    - **obsoleta (solo A):** una respuesta 200 cuyo `index_version` es menor que el más alto que
      la pasarela ya había servido antes. En B el campo va vacío y nunca cuenta.
  - **Dónde sale:**
    - `timeline.csv`: dos columnas nuevas al final, `gateway_retried` y `stale_answers`, por
      segundo. Van vacías si la ejecución no tiene el log de la pasarela;
    - `summary.md`, disponibilidad: dos columnas por ventana, los periodos con reintentos y con
      respuestas obsoletas, y cuántas reintentadas empezó cada instancia.
  - **Probado** sobre una F1 corta del Diseño A en el portátil, recogida con `collect.sh`:
    - 6 búsquedas reintentadas, todas en el segundo 71 y empezadas en la instancia de la máquina
      que acababa de volver. Es el 503 `index_not_loaded` que describe `nginx.conf`: la instancia
      contesta antes de que Consul sepa que aún no está lista;
    - 0 respuestas obsoletas, y es correcto: el snapshot 4 empezó a servirse cuando k6 ya había
      parado.
  - **Límites:**
    - nginx apunta la hora en segundos enteros. Basta para la línea de tiempo, pero la cuenta
      por ventana empieza en el segundo entero en que empieza la ventana;
    - "obsoleta" se mide contra lo que la pasarela ya había servido, no contra el puntero de
      MongoDB. Lo que se ve es el tiempo que tardan las instancias en cargar el snapshot nuevo.
      Saldrán algunas en cada publicación aunque no haya caída, y es lo esperado en el Diseño A
      (#25);
    - las peticiones a `/books/{id}` también cuentan: la pasarela no distingue las búsquedas de
      k6 de otras peticiones públicas.
- **Implementación, la prueba corta de los niveles de clientes (2026-12-08).** Va en el ensayo del
  miércoles 9 (`RUNBOOK.md`, "Rehearsal lab session"), solo en el A, que se espera que aguante más.
  Los niveles que saturan al A saturan también al B.
  - **La prueba:** un bloque de escala en C4 con `LEVELS=1,25,100,200,400,800` y una sola
    repetición (`lab-2026-12-09-a-levels`).
  - **Saturado** es el primer nivel en que el p95 pasa de 500 ms, los errores llegan al 1 % (los
    límites de la capacidad con garantía, punto 4) o las búsquedas/s crecen menos de un 10 % sobre
    el nivel anterior.
  - **El jueves se quedan cuatro niveles,** para no cambiar el tiempo previsto:
    - saturado en 200 o antes: `1,25,100,200`, los de siempre;
    - en 400: `1,25,200,400`;
    - en 800, o sin saturar: `1,25,400,800`.
  - El Integrador apunta aquí los niveles elegidos y la ejecución que los respalda.
  - **Elegidos (2026-12-09): `1,25,100,200`, los de siempre.** En `lab-2026-12-09-a-levels`, de
    100 a 200 clientes las búsquedas/s no crecen (32.441 → 31.927), así que satura en 200. El p95
    sigue en 11,5 ms y no hay errores.
- **Ensayo del 2026-12-09 (L4): lo que cambia para el jueves.** Ejecuciones `lab-2026-12-09-a-load`,
  `-a-levels`, `-a-f1`, `-a-f1-2` y `-b-load`.
  - **El generador de carga se satura antes que el Diseño A.** `pc-1426` (i5-12400F, 12 hilos) usa
    10,7–11,7 núcleos desde 100 clientes, mientras cada trabajadora usa unos 3 de sus 8 y `pc-1427`
    unos 2,5. La capacidad con garantía del A (32.441 búsquedas/s) es, por tanto, el límite de
    k6, no el del clúster. **Decidido por Tomás: no se cambia nada la víspera;** el informe la da
    como cota inferior ("el A aguanta al menos esto") y lo declara como límite (§4.3). El muestreo
    del generador (punto 5) es justo lo que lo detecta. Lo que cambiaría la conclusión: que el B
    también llegara a ese techo; entonces la comparación de capacidad sería inconcluyente y se
    diría así, con el experimento que lo resolvería (dos generadores).
  - **Tiempo real por bloque: unos 16 min,** no los 12 del presupuesto: el bloque (~10 min), la
    pausa o la reanudación, el minuto de espera y los envíos. Cada caída, también unos 16 min. El
    cambio de A a B, unos 11,5 min. Todo el plan necesita ~4 h 48 min, y el jueves solo hay 4 h
    (a las 18:30 el aula tiene clase y se reinician los equipos).
  - **Plan del jueves (decidido por Tomás): una cola en orden de importancia,** en el `RUNBOOK.md`
    ("Fifth lab session"): el A entero, el cambio a B y en el B `c4`, `c2`, `f1`, `c3`, `base`,
    `f2`, `f3`. Ningún bloque empieza después de las 17:58; todo apagado a las 18:15. Al ritmo del
    ensayo se llega a `b-f1`. **Lo que falte va al viernes desde las 12:30** (`RUNBOOK.md`,
    "Reserve lab session"): se monta solo el diseño que tenga ejecuciones pendientes, se carga la
    base y las tandas que ese diseño ya pasó el jueves, en el mismo orden, y se sigue la cola.
  - **Diferencia inevitable que añade ese orden (§4.1):** en el B, C2 y F1 van antes que C3 y la
    base, así que cada configuración del B encuentra algunos libros de actualización más que su
    pareja del A (hasta 55 de unos 1.100, un 5 %). Se da en el informe junto a la de las tandas.
  - **Comprobación final de las 29 consultas (revisión del 2026-12-09, aprobada por Tomás).** Al
    terminar el último bloque de cada diseño (`f3`), ya han entrado los 200 libros de
    actualización: `control -check-queries` contra `smoke+base+update.json` (1.220 libros). Cubre
    dos cosas que faltaban:
    - comprobar las respuestas esperadas después de todas las caídas (§5.3, "check expected query
      results"), además de la conciliación libro a libro;
    - la equivalencia de A y B con el mismo estado lógico completo del índice (§4.1), no solo con
      los 1.020 libros de la carga.
    Su salida va con los envíos de `f3`. Si no da 29 de 29, es un resultado que explicar, no una
    razón para parar la sesión.
  - **Cuatro fallos del ensayo, arreglados en L5** (rama `fix/rehearsal-findings`):
    - el montaje `./dist/samples` del sampler hacía que Docker creara `dist/` como `root`, y
      `node.sh control` no podía escribir: `node.sh` crea ahora `dist/samples` antes de cada
      `docker compose`;
    - `collect.sh` enviaba el `docker logs` entero de cada contenedor en cada envío: el log de la
      pasarela llegó a 7,4 GB y el de cada trabajadora a 1,6 GB, y el servidor de resultados los
      rechazaba (413). Ahora envía cada log comprimido y solo desde el último envío de otra
      ejecución; `runreport` y `node_task_matrix.sh` leen los `.gz`;
    - `scripts/fault.sh` estaba en git sin permiso de ejecución, y la caída de `a-f1` llegó tarde
      (segundo 116) y no pilló tareas en vuelo. Se repitió como `a-f1-2`, con 8 tareas recogidas
      por otras trabajadoras;
    - el aviso de `block.sh` "no task was in flight" miraba los reintentos acumulados y no saltó
      en `a-f1`: ahora cuenta solo los reclamados después de la caída.
  - **Logs grandes en el repositorio (decidido por Tomás, 2026-12-09):** los de las ejecuciones
    de carga alta no caben en git: GitHub rechaza ficheros de más de 100 MB y avisa desde 50 MB.
    - **Regla:** todo fichero de `results/<run_id>/` de más de 25 MB va como adjunto de una
      Release de GitHub de este repositorio, una por sesión, con la etiqueta de lo desplegado
      (`lab-2026-12-09`, `lab-2026-12-10`). El adjunto se llama `<run_id>.<máquina>.<fichero>`.
      En git quedan los demás ficheros y el `SHA256SUMS` de cada máquina, y además dos ficheros
      por ejecución:
      - `large-files.txt`: el SHA-256, el tamaño, la ruta y el adjunto de cada fichero grande;
      - un `.gitignore` que deja fuera las copias locales.
      El README de la ejecución dice cómo recuperarlos.
    - **Por qué:** §6.2 pide los logs y medidas en bruto con el repositorio, y la Release es del
      mismo repositorio, con el mismo acceso. Cada adjunto admite hasta 2 GB, así que cabe hasta el
      log de pasarela de 1 GB de `a-f1-2`.
    - **Descartado:** Git LFS, cuya cuota gratuita (1 GB de almacenamiento y de descarga al mes)
      no llega ni para el ensayo (3,7 GB comprimidos); y dejarlos solo en el USB, fuera del
      repositorio.
    - **Los que llegaron sin comprimir** (los logs de las trabajadoras en `a-levels` y `a-f1-2`) se
      comprimieron en el portátil tras `accept`, comprobando antes su `SHA256SUMS`. Desde L5,
      `collect.sh` ya los envía comprimidos.
- **Implementación, el guion del vídeo (2026-12-08).** Borrador en `docs/video_script.md` para P4.
  Lo revisan Alejandro y Carlos.
  - **Decidido por Tomás:**
    - subtítulos en inglés, puestos al editar; en el aula nadie habla a la cámara;
    - se graba la pantalla con el grabador de Fedora, más un móvil para el aula. Se prueba en el
      ensayo del miércoles.
  - **No se ejecuta nada aparte para el vídeo:** las escenas son las ejecuciones del jueves `a-load`,
    `a-c4`, `a-f1`, `b-load` y `b-f1`.
  - **`scripts/watch_gateway.sh`:** enseña segundo a segundo cuántas búsquedas sirve cada instancia
    y cada cambio del grupo de la pasarela. Solo lee el log de la pasarela, así que no añade
    peticiones a los bloques medidos. Probado con el log de `lab-2026-12-07-fault-b`.

## #29 — El análisis de los resultados se hace con Python

- **Fecha:** 2026-12-11. **Decidida por:** Tomás (Integrador), en el chat, al empezar A1.
- **Decisión:** las tablas y las gráficas que comparan A y B (A1) se hacen con scripts de Python
  en `scripts/`, como `generate_charts.py` en el Stage 2. Salen a `docs/analysis/`: cada tabla en
  Markdown, con sus run IDs y unidades, y un CSV con los valores de cada tabla y cada gráfica.
  - Leen lo que `runreport` ya escribió en `results/<run_id>/` (`summary.md`, `timeline.csv`,
    `resources.csv`): no se vuelve a medir ni a calcular nada que `runreport` ya calcula.
  - Python 3.10 o posterior. Las tablas solo usan la biblioteca estándar; las gráficas usan
    matplotlib 3.7 o posterior, que se anota en el script que la necesita. Cada gráfica sale a
    `docs/figures/` en PDF (para el informe) y PNG (para el README), sin fecha en sus metadatos,
    para que repetir el script dé los mismos ficheros. Su vista en tabla es la tabla de
    `docs/analysis/` de la que sale.
  - Lo generado no se edita a mano: se cambia el script y se vuelve a ejecutar.
- **Alternativa descartada:** hacerlo en Go, dentro de `runreport`. Todo quedaría en un lenguaje,
  pero la biblioteca estándar de Go no dibuja gráficas y habría que añadir una dependencia nueva.
- **Primer script:** `scripts/compare_designs.py`, las tablas de escala A frente a B
  (`docs/analysis/scaling.md` y `scaling.csv`); sus gráficas, `scripts/scaling_figures.py`. Las
  caídas: `scripts/compare_faults.py` (`docs/analysis/faults.md`) y `scripts/fault_figures.py`.
  La escala del corpus: `scripts/corpus_scale.py` (`docs/analysis/corpus_scale.md`) y
  `scripts/corpus_figures.py`.

## #30 — Recomendación: el Diseño A para la carga probada

- **Fecha:** 2026-12-11. **Decidida por:** Tomás (Integrador), en el chat, tras ver las tres
  comparaciones (escala, caídas y tamaño del corpus). Responde a la pregunta de #28 y al §4.3 del
  enunciado.
- **Decisión:** se recomienda el Diseño A para una biblioteca con muchas búsquedas y
  actualizaciones de vez en cuando. El razonamiento completo, con run IDs, está en
  `docs/analysis/recommendation.md` (en inglés, escrito a mano a partir de las tablas generadas).
- **Por qué:** más capacidad en cada tamaño de clúster, una latencia que no depende de la
  palabra, ningún corte con 3 máquinas caídas y mucho menos CPU por búsqueda. El precio aceptado
  es la frescura: alrededor de un minuto, con respuestas viejas mientras se cambia de snapshot.
- **Lo que la cambiaría:** un catálogo de más de unos 50.000 libros (el índice deja de caber en
  la memoria de cada instancia), novedades que deban verse en segundos, o una carga con muchas
  escrituras.
- **No concluyente:** el techo real del A (lo limitó el generador de carga), la capacidad del B
  con otras lecturas o más shards, y la extrapolación lineal a 70.000 libros. El documento dice
  qué experimento resolvería cada uno.

## #31 — La página web de búsqueda entra en el repositorio como extra

- **Fecha:** 2026-12-11. **Decidida por:** Tomás (Integrador), en el chat, antes de pasar el relevo
  a Javier. La página la hizo Javier; se dejó fuera de git hasta después de la S3 (decidido por
  Tomás el 2026-12-07), para no tocar nada probado antes de medir.
- **Decisión:** `web/` entra tal cual: una página estática (HTML, CSS y JavaScript, sin
  compilación ni dependencias) que llama solo a la API pública de la pasarela (`GET /search`,
  `GET /search/filters`, `GET /books/{id}`, puerto 7003) con la política CORS que ya tiene el rol
  de búsqueda. Tiene un modo sin clúster (`?demo=1`) con las respuestas esperadas de las consultas
  fijas. Cómo usarla, en `web/README.md`.
- **Por qué:**
  - No cambia ningún servicio, despliegue ni medida: lo medido en el laboratorio sigue valiendo.
  - Sirve para enseñar el buscador en la defensa; con ella en git, el árbol de trabajo queda limpio.
- **Lo que no es:** no puntúa (el enunciado no pide interfaz y `CLAUDE.md` §1 dice "no UI"), así
  que el informe la nombra como mucho como extra. No se cambia CORS para que la página lea
  `X-Served-By`: tocaría código ya probado en el laboratorio.

## Decisiones heredadas del Stage 2 (vigentes salvo entrada nueva que las sustituya)

Fuentes: `../stage_2/docs/report/report.tex` (§"From the measurements to the Stage 3 evolution" y
tabla de supuestos de una sola máquina), `../stage_2/docs/evidence/benchmark_protocol.md`,
`../stage_2/docs/mongodb.md`, `../stage_2/docs/architecture.md`.

### Arquitectura y datos
- **H1 — Go y arquitectura hexagonal.** Los cambios del Stage 3 son adaptadores y puertos nuevos,
  no reescrituras de los núcleos. El enunciado del Stage 3 no impone lenguaje (el del Stage 2 pedía
  Java/Javalin y se justificó Go), así que no hay desviación que justificar esta vez.
- **H2 — Un solo tokenizer** (`internal/indexer`) para indexar y para buscar. El enunciado (§4.1)
  exige el mismo tokenizer en las ejecuciones pareadas: los dos diseños usan exactamente este.
- **H3 — Publicación por libro: "en obras" → "publicado".** Es la unidad de visibilidad: nadie ve
  un libro a medias. Es la base de la "regla de visibilidad" que el enunciado (§2.3) pide
  documentar por diseño. En un replica set, los pasos de publicación usan `w: majority` y las
  lecturas `readConcern: majority`, para que un libro publicado no se pierda en un cambio de
  primario.
- **H4 — Idempotencia en todas las escrituras** (reingestar un libro guardado responde
  `available`; reindexar no duplica). Es lo que hace seguros los reintentos y las tareas
  reasignadas tras una caída; las pruebas de integridad (§5.3) se apoyan en ella.
- **H5 — Contrato de la API pública de búsqueda:** `GET /search` (máx. 10 términos, máx. 100
  resultados, filtros combinados con AND), `GET /books/{id}`, `GET /search/filters`. Se mantiene
  como API pública del Stage 3; lo interno y la salud quedan fuera (enunciado §3.3).
- **H6 — Formato del índice: hay que cambiarlo.** El Stage 2 guarda una ficha por palabra con todos
  sus libros dentro. El Stage 2 midió que eso provoca contención entre escrituras (48 % de
  eficiencia con 10 escrituras a la vez aunque sobraba CPU) y tiene el límite de 16 MB por
  documento. Su propia propuesta para el Stage 3: un documento por pareja (palabra, libro) y, si se
  trocea, clave de sharding hash sobre la palabra. Es obligatorio si el Diseño B es MongoDB.
  **Hecho en #12** (con clave por rangos, no hash, si se trocea).
- **H7 — Sustituir `renameCollection` por un puntero de versión.** La reconstrucción del Stage 2
  renombra colecciones, lo cual no funciona en colecciones troceadas y deja una ventana mixta. Se
  sustituye por un documento que apunta a la versión vigente, resuelto una vez por petición. Encaja
  también con la publicación por versiones del Diseño A. **Hecho en #12.**

### Coordinación
- **H8 — Lo que solo funcionaba en una máquina se sustituye:** el single-flight en memoria, los
  semáforos por proceso (8 descargas, 8 indexaciones), el claim en memoria y el `flock` del Control
  Module protegen solo dentro de un proceso o de una máquina. Se sustituyen por tareas compartidas
  con lease. El límite de peticiones a Gutenberg pasa a ser global, no por réplica.
- **H9 — Leases con fencing token y hora del servidor.** El lease de reconstrucción del Stage 2
  caduca según el reloj del cliente; entre máquinas los relojes no coinciden. Se usa la hora del
  servidor de datos y un número que siempre crece (fencing token) para que un trabajador "dormido"
  no escriba tarde.
- **H10 — La coordinación central no era un problema de velocidad sino de disponibilidad.** El
  Control Module costaba como mucho un 2,6 % del tiempo. Sustituirlo por tareas compartidas se
  justifica por tolerancia a fallos, no por rendimiento; no hay que venderlo como mejora de
  velocidad.
- **H11 — Salud dividida en "vivo" y "listo".** La de "listo" incluye la conexión con el backend
  del índice. nginx ya expulsaba una réplica tras 3 fallos; en el Stage 3 lo decide la readiness
  del discovery.

### Benchmarks
- **H12 — Disciplina de medida que se conserva:** k6 en modelo cerrado y sin pausa entre
  peticiones; escalones de clientes (búsqueda 1/10/50/100, indexación 1/5/10); subida de 10 s y
  30 s midiendo por escalón; mezcla de consultas con semilla fija (2026); base de datos de
  benchmark nueva en cada ejecución; una pasada de calentamiento descartada; tabla de la máquina
  rellenada antes de medir; muestreo de CPU/memoria cada 3 s; comprobación de coherencia con la ley
  de Little (clientes = respuestas por segundo × tiempo de respuesta).
- **H13 — Debilidades que el propio Stage 2 reconoció y el Stage 3 debe corregir:** ejecuciones
  únicas (ahora ≥3 repeticiones, con intervalo de confianza); generador de carga en la misma
  máquina que los servicios (ahora en un nodo propio); frecuencia de CPU y contadores del servidor
  sin registrar; dimensionar por núcleos físicos y no lógicos; contenedores sin límites de CPU.
- **H14 — Lo que ya sabemos que limita cada servicio**, para plantear hipótesis y no para repetir
  números: la búsqueda estaba limitada por la CPU de MongoDB (94–97 % del coste de una consulta),
  por eso 2 réplicas de Search en una sola máquina no ganaban nada; la indexación por contención
  en las fichas de palabra (H6); la ingesta por la red, no por CPU. Hipótesis para la comparación:
  el Diseño A quita la base de datos del camino de cada consulta y el Diseño B la mantiene
  repartida; el benchmark debe confirmarlo o refutarlo.
- **H15 — Corpus:** el Stage 2 usó una lista fija de 20 libros para la sesión oficial y una
  siembra de 300 libros para la carga de búsqueda (`test/load/seed_corpus.sh`). El Stage 3 lo
  sustituye por la decisión #7.
