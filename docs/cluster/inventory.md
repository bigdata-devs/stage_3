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

Etiqueta desplegada: `lab-2026-11-18` (si se llegó a desplegar).

| hostname | IPv4 LAN | CPU | núcleos | RAM | disco libre | arquitectura | sistema | docker | compose | docker sin sudo |
|---|---|---|---|---|---|---|---|---|---|---|
| | | | | | | | | | | |

| hostname | puesto | tipo en `lab.hosts` (infra / worker) | notas |
|---|---|---|---|
| | | | |

### Red

- ¿Las máquinas del laboratorio se ven entre sí? (`net_check.sh`: `refused` u `open` = sí;
  `timeout` = no)
- ¿Ven al portátil (paquete en el puerto 8090, espejo de libros en el 8080)? ¿Por wifi o por
  cable?
- Puertos bloqueados, si los hay:

### Docker tras reiniciar

- ¿Sigue Docker instalado después de reiniciar una máquina? (`DECISIONS.md` #9)

### Otras notas
