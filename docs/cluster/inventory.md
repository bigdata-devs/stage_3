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
