# Inventario del clúster

Máquinas reales en las que se despliega Boogle Engine. Lo mantiene **Laboratorio** (Alejandro y
Carlos), `CLAUDE.md` §6–7. Documento interno, en español (`CLAUDE.md` §2.1). Los pasos exactos del
primer miércoles están en `RUNBOOK.md`, sección "First lab session".

## Cómo se rellena

1. En cada máquina, después de `bash fetch.sh <paquete> none`:
   `~/boogle/scripts/lab_inventory.sh`. Copiar la **última línea** (una fila de la tabla) en la
   sesión que toque.
2. Apuntar a mano lo que el script no puede saber: el puesto (dónde está la máquina en la sala),
   y las notas (si hace falta `sudo`, si algo falló, el error exacto).
3. Desde cada máquina, `scripts/net_check.sh deploy/cluster/lab.hosts`: resumir el resultado en
   "Red".
4. Las IPs de esta tabla son las que van en `deploy/cluster/lab.hosts`. Las IPs pueden cambiar de
   un miércoles a otro: comprobarlas cada sesión.

## Sesión 2026-11-18

Etiqueta desplegada: `lab-2026-11-18` (`7a715c5`). Ejecución: `results/lab-2026-11-18-phase1/`.

| hostname | IPv4 LAN | CPU | núcleos | RAM | disco libre | arquitectura | sistema | docker | compose | docker sin sudo |
|---|---|---|---|---|---|---|---|---|---|---|
| pc-1424 | 10.22.146.88 | Intel(R) Core(TM) i7-9700 CPU @ 3.00GHz | 8 | 15.5 GiB | 85G | x86_64 | Fedora Linux 44 (Workstation Edition) | 29.6.2 | 5.3.1 | yes |
| pc-1423 | 10.22.146.87 | Intel(R) Core(TM) i7-9700 CPU @ 3.00GHz | 8 | 15.5 GiB | 85G | x86_64 | Fedora Linux 44 (Workstation Edition) | 29.6.2 | 5.3.1 | yes |
| pc-1415 | 10.22.146.79 | Intel(R) Core(TM) i7-9700 CPU @ 3.00GHz | 8 | 15.5 GiB | 85G | x86_64 | Fedora Linux 44 (Workstation Edition) | 29.6.2 | 5.3.1 | yes |
| pc-1416 | 10.22.146.80 | Intel(R) Core(TM) i7-9700 CPU @ 3.00GHz | 8 | 15.5 GiB | 85G | x86_64 | Fedora Linux 44 (Workstation Edition) | 29.6.2 | 5.3.1 | yes |
| pc-1427 | 10.22.146.91 | 12th Gen Intel(R) Core(TM) i5-12400F | 12 | 31.2 GiB | 85G | x86_64 | Fedora Linux 44 (Workstation Edition) | 29.6.2 | 5.3.1 | yes |

La segunda IP que imprime el script en cada máquina, `172.17.0.1`, es la red interna de Docker
(`docker0`), no la LAN; se ha quitado de la tabla.

| hostname | puesto | tipo en `lab.hosts` (infra / worker) | notas |
|---|---|---|---|
| pc-1424 | Alejandro | worker | |
| pc-1423 | Javier | worker | |
| pc-1415 | Aythami | worker | |
| pc-1416 | Tomás | worker | |
| pc-1427 | Carlos | infra | hardware distinto (i5-12400F, 12 hilos, 31 GiB): por eso es la infra, y las cuatro trabajadoras son iguales |

### Red

- ¿Las máquinas del laboratorio se ven entre sí? **Sí.** `net_check.sh` desde las cinco: todos los
  puertos `refused` antes de arrancar, ningún `timeout`. Con el clúster arrancado, los cinco
  agentes de Consul `alive` y la pasarela llega a los cuatro trabajadores.
- ¿Ven al portátil? **Sí**, con el portátil en la wifi eduroam (IP de ese día `10.195.15.75`) y
  las máquinas por cable: paquete (8090), espejo de libros (8080) y subida de logs (8080).
- **Al revés, no:** desde el portátil, las conexiones a las máquinas del laboratorio (7000, 7003,
  8099) dan `timeout`. Lo que tenga que salir del laboratorio lo envían las máquinas al portátil.
- Puertos bloqueados entre máquinas del laboratorio: ninguno de los nuestros (8300, 8301, 27017,
  3900, 7003, 7000). Fedora no pidió abrir nada en su cortafuegos.

### Docker tras reiniciar

- `pc-1416`, apagada y encendida (`uptime -p`: `up 1 minute`): **Docker sigue instalado
  (29.6.2) y `~/boogle` sigue ahí.** Una sola observación en una máquina (`DECISIONS.md` #9).

### Otras notas

- Todas las máquinas usan la cuenta `entrar`, con la carpeta personal en `/users/entrar`.
- La segunda IP que imprime `lab_inventory.sh` (`172.17.0.1`) es la red interna de Docker; no va
  en `lab.hosts`.
- Lo que se desplegó y sus logs: `results/lab-2026-11-18-phase1/`.

## Sesión 2026-12-02

Etiqueta desplegada: `lab-2026-12-02` (`0f2452d`). Ejecuciones: `results/lab-2026-12-02-smoke/` y
`results/lab-2026-12-02-base/`. Mismas máquinas, puestos y papeles que el 2026-11-18; las cuatro
trabajadoras con `ingestion,indexing,search`.

| hostname | IPv4 LAN | CPU | núcleos | RAM | disco libre | arquitectura | sistema | docker | compose | docker sin sudo |
|---|---|---|---|---|---|---|---|---|---|---|
| pc-1424 | 10.22.146.88 | Intel(R) Core(TM) i7-9700 CPU @ 3.00GHz | 8 | 15.5 GiB | 85G | x86_64 | Fedora Linux 44 (Workstation Edition) | 29.6.2 | 5.3.1 | yes |
| pc-1423 | 10.22.146.87 | Intel(R) Core(TM) i7-9700 CPU @ 3.00GHz | 8 | 15.5 GiB | 85G | x86_64 | Fedora Linux 44 (Workstation Edition) | 29.6.2 | 5.3.1 | yes |
| pc-1415 | 10.22.146.79 | Intel(R) Core(TM) i7-9700 CPU @ 3.00GHz | 8 | 15.5 GiB | 84G | x86_64 | Fedora Linux 44 (Workstation Edition) | 29.6.2 | 5.3.1 | yes |
| pc-1416 | 10.22.146.80 | Intel(R) Core(TM) i7-9700 CPU @ 3.00GHz | 8 | 15.5 GiB | 85G | x86_64 | Fedora Linux 44 (Workstation Edition) | 29.6.2 | 5.3.1 | yes |
| pc-1427 | 10.22.146.91 | 12th Gen Intel(R) Core(TM) i5-12400F | 12 | 31.2 GiB | 79G | x86_64 | Fedora Linux 44 (Workstation Edition) | 29.6.2 | 5.3.1 | yes |

Las IPs de las cinco máquinas son las mismas que el 2026-11-18. El script imprime además
`172.17.0.1` y `172.18.0.1`: redes internas de Docker, la segunda de los contenedores que quedaban
de la sesión anterior. No van en `lab.hosts`.

### Red

- Entre las máquinas del laboratorio: todos los puertos `refused` antes de arrancar, ningún
  `timeout` (`net_check.sh` desde `pc-1427`). Con el clúster arrancado, los cinco agentes de Consul
  `alive` y las cuatro trabajadoras en el reparto de la pasarela.
- El portátil, en la wifi eduroam con otra IP (`10.195.38.167`; el 2026-11-18 era `10.195.15.75`):
  paquete, espejo y subida de resultados funcionan desde las cinco máquinas. Hay que mirar su IP al
  llegar y corregir `lab.hosts` antes de que las máquinas descarguen el paquete.
- **SSH:** el puerto 22 está abierto en las cuatro trabajadoras, pero la cuenta `entrar` pide clave
  o contraseña. Desde `pc-1427`, `ssh entrar@10.22.146.88` da
  `Permission denied (publickey,gssapi-keyex,gssapi-with-mic,password)`. Hay que dejar una clave de
  `pc-1427` en las trabajadoras antes de la traza de descubrimiento o del caos.

### Disco y Docker entre sesiones

- **Las cinco máquinas conservaban todo lo del 2026-11-18:** imágenes, volúmenes y contenedores de
  Boogle. Docker los había vuelto a arrancar solo al encender, porque tienen
  `restart: unless-stopped`; llevaban entre 7 y 15 minutos `Up` con las imágenes viejas.
  `pc-1427` seguía con el datamart de aquel día. Se borraron (contenedores, volúmenes y redes
  `boogle-`) antes del primer `up` (`DECISIONS.md` #9).
- `pc-1415`, reiniciada al terminar (después de `node.sh down`): `up 1 minute`, Docker 29.6.2,
  `~/boogle` y el volumen `boogle-pc-1415_consul-data` siguen ahí.
- En total: las cinco máquinas en dos semanas, y dos reinicios comprobados (`pc-1416` el
  2026-11-18, `pc-1415` hoy), sin ningún borrado.

## Sesión 2026-12-07 (S1, Diseño A)

Paquete desplegado: el de `lab-2026-12-03` (`93f3915`), no el de `lab-2026-12-07` (`a94601c`) que
pedía el `RUNBOOK.md`. Solo difieren en textos, así que el código y las imágenes son los mismos
(detalle en `results/lab-2026-12-07-design-a/README.md`, "Deployed tag"). Ejecuciones:
`results/lab-2026-12-07-design-a/`, `-discovery-a/` y `-fault-a/`. Dirigió Javier, con su portátil.
Mismas máquinas y puestos que el 2026-12-02. Con `DESIGN=a`, `pc-1427` es la infraestructura, y
`pc-1427`, `pc-1424` y `pc-1423` son las máquinas de datos (`data`). Las cuatro trabajadoras tienen
`ingestion,indexing,search`.

| hostname | IPv4 LAN | CPU | núcleos | RAM | disco libre | arquitectura | sistema | docker | compose | docker sin sudo |
|---|---|---|---|---|---|---|---|---|---|---|
| pc-1424 | 10.22.146.88 | Intel(R) Core(TM) i7-9700 CPU @ 3.00GHz | 8 | 15.5 GiB | 83G | x86_64 | Fedora Linux 44 (Workstation Edition) | 29.6.2 | 5.3.1 | yes |
| pc-1423 | 10.22.146.87 | Intel(R) Core(TM) i7-9700 CPU @ 3.00GHz | 8 | 15.5 GiB | 83G | x86_64 | Fedora Linux 44 (Workstation Edition) | 29.6.2 | 5.3.1 | yes |
| pc-1415 | 10.22.146.79 | Intel(R) Core(TM) i7-9700 CPU @ 3.00GHz | 8 | 15.5 GiB | 84G | x86_64 | Fedora Linux 44 (Workstation Edition) | 29.6.2 | 5.3.1 | yes |
| pc-1416 | 10.22.146.80 | Intel(R) Core(TM) i7-9700 CPU @ 3.00GHz | 8 | 15.5 GiB | 84G | x86_64 | Fedora Linux 44 (Workstation Edition) | 29.6.2 | 5.3.1 | yes |
| pc-1427 | 10.22.146.91 | 12th Gen Intel(R) Core(TM) i5-12400F | 12 | 31.2 GiB | 79G | x86_64 | Fedora Linux 44 (Workstation Edition) | 29.6.2 | 5.3.1 | yes |

Las IPs son las mismas que el 2026-11-18 y el 2026-12-02. La segunda IP del script, `172.17.0.1`, es
la red interna de Docker y no va en `lab.hosts`.

### Relojes (2026-12-07, hacia las 10:07 UTC)

`chronyc tracking` en las cinco máquinas. Todas están sincronizadas con el mismo servidor NTP del
laboratorio (`0A1693CA`, `atlante`), con `Leap status: Normal`.

| hostname | hora UTC al mirar | `System time` (desfase con el NTP) |
|---|---|---|
| pc-1416 | 10:06:44.027 | 2,5 µs lento |
| pc-1427 | 10:06:57.743 | 1,9 µs rápido |
| pc-1423 | 10:06:55.762 | 0,6 µs rápido |
| pc-1415 | 10:07:28.344 | 0,01 µs rápido |
| pc-1424 | 10:07:42.645 | 3,5 µs rápido |

La mayor diferencia entre dos máquinas es de unos 6 µs (`pc-1424` frente a `pc-1416`). Es
despreciable para los alquileres de 30 s y para comparar tiempos de logs de distintas máquinas.

### Red

- Entre las máquinas del laboratorio: `net_check.sh` desde `pc-1427` dio todos los puertos
  `refused` y ningún `timeout`, también `mongo:27017` en las tres máquinas de datos. Con el
  clúster arrancado había cinco agentes de Consul `alive` y el replica set con primario en
  `pc-1427` y dos secundarios.
- El portátil, en la wifi eduroam, tenía otra IP: `10.195.92.55`. Se corrigió `lab.hosts` antes de
  que las máquinas descargaran el paquete. La copia usada está en
  `results/lab-2026-12-07-design-a/lab.hosts`.
- **SSH de `pc-1427` a `pc-1416`, funciona.**
  - Como `entrar` no tiene contraseña, la clave pública se copió a mano: `pc-1427` la sirvió con
    `python3 -m http.server 8765`, y `pc-1416` la añadió a `authorized_keys`.
  - El primer `curl` falló (`Failed to connect`) porque llegó antes de que el servidor escuchara.
  - El puerto 8765 no está bloqueado entre máquinas.

## Sesión 2026-12-07 (S2, Diseño B)

Paquete desplegado: el de `lab-2026-12-07-2` (`d8c60a0`), el que pedía el `RUNBOOK.md`; lo dicen
los cinco `collect.txt`. Ejecuciones: `results/lab-2026-12-07-design-b/`, `-discovery-b/` y
`-fault-b/`. Dirigió Tomás, con su portátil, justo después de la S1 y sin reiniciar las máquinas:
antes de empezar se borraron en las cinco los contenedores, volúmenes y redes `boogle-`.

Mismas máquinas, puestos e IPs que en la S1. Con `DESIGN=b` (`deploy/cluster/lab-b.hosts`):

- `pc-1427` es la infraestructura y tiene tres miembros de MongoDB: `boogle`, `boogle-config` y
  `boogle-rs1`;
- `pc-1424` y `pc-1423` tienen `boogle` y `boogle-config`;
- `pc-1415` y `pc-1416` tienen `boogle-rs1`; `pc-1415` es su primario preferido.

Las cuatro trabajadoras tienen `ingestion,indexing,search`, y cada máquina tiene su `mongos`.

`lab_inventory.sh` dio las mismas filas que en la S1, salvo el disco libre (82–83G en las
trabajadoras, 79G en `pc-1427`).

### Relojes

`node.sh status` mide el desfase de cada miembro de los dos shards contra `pc-1427`: **1 ms como
máximo** (`offset_ms`), antes y después de las pruebas. Es lo que cabe esperar con la resolución en
milisegundos de MongoDB y los ~6 µs que midió `chronyc` en la S1.

### Red

- Entre las máquinas del laboratorio: `net_check.sh` desde `pc-1427` dio los 21 puertos `refused` y
  ningún `timeout`, también `mongo:27017` y `mongo-config:27019` en las tres máquinas `data` y
  `mongo-rs1:27018` en las tres `rs1`.
- El portátil, en la wifi eduroam, tenía otra IP: `10.195.92.96`. Se corrigió `lab-b.hosts` antes de
  que las máquinas descargaran el paquete. La copia usada está en
  `results/lab-2026-12-07-design-b/lab.hosts`; el de `deploy/cluster/` queda como estaba.
- SSH de `pc-1427` a `pc-1416`: sigue funcionando con la clave de la S1.

## Sesión 2026-12-09 (L4, ensayo)

Paquete desplegado: el de `lab-2026-12-09` (`8bc801a`), el que pedía el `RUNBOOK.md`; lo dicen los
treinta `collect.txt`. Ejecuciones: `results/lab-2026-12-09-a-load/`, `-a-levels/`, `-a-f1/`,
`-a-f1-2/` y `-b-load/`. Dirigió Tomás, con su portátil, de 12:30 a 16:30 (hora de la sala).

Las cinco máquinas de siempre, con las mismas IPs y puestos que el 2026-12-07 (A con `lab.hosts`,
B con `lab-b.hosts`). **Primera sesión con el sexto ordenador,** `pc-1426`, como generador de carga
(`loadgen`, `DECISIONS.md` #22): sirve el espejo de libros y ejecuta k6, `control` y la sonda. Su
fila, de `lab_inventory.sh`:

| hostname | IPv4 LAN | CPU | núcleos | RAM | disco libre | arquitectura | sistema | docker | compose | docker sin sudo |
|---|---|---|---|---|---|---|---|---|---|---|
| pc-1426 | 10.22.146.90 | 12th Gen Intel(R) Core(TM) i5-12400F | 12 | 31.2 GiB | 82G | x86_64 | Fedora Linux 44 (Workstation Edition) | 29.6.2 | 5.3.1 | yes |

Tiene el mismo hardware que `pc-1427`. En `lab-2026-12-09-a-levels` usó 10,7–11,7 de sus 12 hilos
desde 100 clientes: es el cuello de botella del Diseño A (`DECISIONS.md` #28).

### Relojes (2026-12-09, hacia las 12:45 UTC)

`chronyc tracking` en las seis. Todas con el servidor NTP del laboratorio (`0A1693CA`, `atlante`) y
`Leap status: Normal`.

| hostname | hora UTC al mirar | `System time` (desfase con el NTP) |
|---|---|---|
| pc-1427 | 12:45:30.500 | 6,054 µs lento |
| pc-1426 | 12:45:44.292 | 1,878 µs lento |
| pc-1424 | 12:45:50.888 | 0,021 µs rápido |
| pc-1416 | 12:45:51.083 | 0,018 µs rápido |
| pc-1423 | 12:45:58.895 | 0,732 µs rápido |
| pc-1415 | 12:46:28.491 | 0,002 µs rápido |

La mayor diferencia entre dos máquinas es de unos 7 µs. El `clocks.txt` de cada ejecución da el
desfase de cada una frente a `pc-1426`. Con el B arrancado, `node.sh status` dio 1 ms como máximo
(`offset_ms`).

### Red

- Entre las máquinas del laboratorio: `net_check.sh` desde `pc-1426` dio todos los puertos `open`,
  con el clúster arrancado.
- El portátil, en la wifi eduroam, tenía otra IP: `10.195.113.2`. Se corrigieron `lab.hosts` y
  `lab-b.hosts` en la sala, con la línea `loadgen` de `pc-1426` y sin `MIRROR_URL`. Así quedaron en
  `main` (`0902884`).

### Disco y Docker

- El montaje `./dist/samples` del muestreo hizo que Docker creara `~/boogle/dist` como `root` en
  las seis, y `node.sh control` no podía escribir (arreglado en L5, `f7c819c`).
- Para el vídeo se probó en un séptimo ordenador libre el grabador de pantalla de Fedora: funciona.
  El vídeo de prueba está en el USB.
