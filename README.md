# l-respaldos-back

API REST en Go para gestionar y disparar respaldos vía `rsync`. Los destinos, rutas y exclusiones se administran por HTTP y las ejecuciones de respaldo quedan registradas con su progreso por ruta.

## Stack

- Go 1.25
- [gorilla/mux](https://github.com/gorilla/mux) — router
- [pgx/v5](https://github.com/jackc/pgx) (`pgxpool`) — driver Postgres
- [ozzo-validation](https://github.com/go-ozzo/ozzo-validation) — validación de requests
- [godotenv](https://github.com/joho/godotenv) — carga de `.env`
- `rsync` (binario del sistema) — motor real del respaldo

## Requisitos

- Go 1.25+
- Postgres accesible
- `rsync` instalado (y, para destinos `ssh`, acceso SSH sin password al host destino)

## Configuración

Crear un `.env` en la raíz del proyecto (no se versiona):

```env
PUERTO=8080
DB_URL=postgres://usuario:password@host:5432/nombre_db
```

`main.go` hace `godotenv.Load("./.env")` y aborta (`log.Fatal`) si falta.

## Levantar el proyecto

```bash
# 1. Crear el esquema (no hay herramienta de migraciones, es un dump manual)
psql "$DB_URL" -f tablas.sql

# 2. Instalar dependencias
go mod download

# 3. Levantar la API
go run .
```

```bash
go build -o l-respaldos-back .   # build
go vet ./...                     # chequeos estáticos
gofmt -w .                       # formateo
```

No hay tests automatizados en el repo. Las pruebas manuales de cada endpoint están en archivos
`.http` (formato REST Client de VS Code) junto a cada controller, con `@baseUrl = http://localhost:8080/api`.

## Arquitectura

```
main.go        bootstrap: env → pgxpool → ping → rutas del router → ListenAndServe
controller/    handlers HTTP con SQL inline (sin capa de repositorio)
modelos/       structs de request/response + validación (ozzo-validation)
utils/         RespondwithJSON (respuestas JSON uniformes) y Respaldar (motor de rsync)
tablas.sql     esquema completo de Postgres
```

Patrón de handler — la conexión se inyecta por closure, sin capa de repositorio intermedia:

```go
func CreateDestino(conn *pgxpool.Pool) http.HandlerFunc {
    return func(w http.ResponseWriter, r *http.Request) { /* SQL directo acá */ }
}
```

Por entidad hay tres structs en `modelos/`: `X` (lectura completa), `XCrear`, `XEditar` — estos
dos últimos con `Validate()`. Respuestas siempre vía `utils.RespondwithJSON`; mensajes de
error/estado con `modelos.MensajeResponse`.

Código, campos JSON, columnas de DB y mensajes están en español (`nombre`, `ruta_destino`,
`creado_en`, etc.).

### Modelo de datos

- **`destinos`** — hosts `ssh` (`ssh_usuario` + `host`) o `usb` (`ruta_destino` local/montada).
- **`rutas`** — carpetas a respaldar (`~/Documents/dev`, etc.), entidad global.
- **`exclusiones`** — patrones `--exclude` de rsync, globales o específicos de una ruta.
- **`ruta_exclusiones`** — N:N ruta↔exclusión (solo aplica cuando la exclusión no es global).
- **`destino_rutas`** — N:N destino↔ruta: qué rutas se respaldan a qué destino. Una misma ruta
  puede ir a varios destinos.
- **`ejecuciones`** / **`ejecucion_items`** — una corrida de respaldo y su detalle por ruta
  (estado, salida, error, duración).
- **`programaciones`** — tabla existente para respaldos por cron; **sin implementar** todavía
  (no tiene modelo ni endpoints).

### Motor de respaldo (`utils/respaldo.go`)

`Respaldar(ruta, destino, esUsb, exclusiones)` es una función pura (sin DB, sin HTTP): arma el
comando como `[]string` de argumentos y ejecuta `exec.CommandContext(ctx, "rsync", args...)`
directo — **no** `sh -c` — porque `ruta`/`patron` llegan por HTTP y podrían traer inyección de
comandos. Timeout duro de 2h. La orquestación (qué ruta, qué destino, cómo se guarda el
resultado) vive en el controller, no acá.

### Flujo de una ejecución de respaldo

1. `POST /api/ejecuciones` valida el body, carga el destino activo, carga las rutas activas
   **vinculadas a ese destino** (`destino_rutas`), inserta la fila en `ejecuciones` + un
   `ejecucion_items` por ruta (estado `pendiente`), lanza el trabajo en background y responde
   **`202`** de inmediato con `{"id": <ejecucion_id>}`.
2. En background, una goroutine por ruta corre `rsync`, con su propio `recover()` — un fallo en
   una ruta no aborta las demás. Cada item pasa `pendiente → en_progreso → ok/error`.
3. Al terminar todas las rutas, la ejecución cierra en `exito` (todas ok), `error` (todas
   fallaron) o `parcial` (mezcla).
4. El cliente hace **polling** con `GET /api/ejecuciones/{id}` para ver el progreso.

## Endpoints

Base: `/api`. Paginación opcional en los listados vía `?pagina=&cantidad=` (default `1`/`20`).

### Destinos

| Método | Ruta | Descripción |
|---|---|---|
| GET | `/destinos` | listar |
| GET | `/destinos/{id}` | detalle |
| POST | `/destinos` | crear |
| PUT | `/destinos/{id}` | editar |
| DELETE | `/destinos/{id}` | eliminar |

### Rutas

| Método | Ruta | Descripción |
|---|---|---|
| GET | `/rutas` | listar |
| GET | `/rutas/{id}` | detalle |
| POST | `/rutas` | crear |
| PUT | `/rutas/{id}` | editar |
| DELETE | `/rutas/{id}` | eliminar |

### Exclusiones

| Método | Ruta | Descripción |
|---|---|---|
| GET | `/exclusiones` | listar |
| GET | `/exclusiones/{id}` | detalle |
| POST | `/exclusiones` | crear |
| PUT | `/exclusiones/{id}` | editar |
| DELETE | `/exclusiones/{id}` | eliminar |

### Vínculo ruta ↔ exclusión

| Método | Ruta | Descripción |
|---|---|---|
| GET | `/rutas/{id}/exclusiones` | exclusiones de una ruta |
| POST | `/rutas/{id}/exclusiones` | vincular (`{"exclusion_id": N}`) |
| DELETE | `/rutas/{id}/exclusiones/{exclusionId}` | desvincular |

### Vínculo destino ↔ rutas

| Método | Ruta | Descripción |
|---|---|---|
| GET | `/destinos/{id}/rutas` | rutas vinculadas a un destino |
| POST | `/destinos/{id}/rutas` | vincular (`{"ruta_id": N}`) |
| DELETE | `/destinos/{id}/rutas/{rutaId}` | desvincular |

### Ejecuciones de respaldo

| Método | Ruta | Descripción |
|---|---|---|
| POST | `/ejecuciones` | dispara un respaldo (`202`, no bloquea) |
| GET | `/ejecuciones` | historial paginado |
| GET | `/ejecuciones/{id}` | detalle + items (polling de progreso) |

Ejemplo — disparar y consultar:

```json
// POST /api/ejecuciones
// body
{ "destino_id": 1, "disparado_por": "manual" }

// 202
{ "id": 42 }
```

```json
// GET /api/ejecuciones/42
{
  "id": 42,
  "destino_id": 1,
  "iniciado_en": "2026-07-29T10:00:00Z",
  "finalizado_en": "2026-07-29T10:00:05Z",
  "duracion_ms": 5123,
  "estado": "parcial",
  "disparado_por": "manual",
  "items": [
    { "id": 1, "ejecucion_id": 42, "ruta_id": 3, "estado": "ok", "salida": "...", "error_msg": null, "iniciado_en": "...", "finalizado_en": "...", "duracion_ms": 2000 },
    { "id": 2, "ejecucion_id": 42, "ruta_id": 5, "estado": "error", "salida": null, "error_msg": "rsync: connection unexpectedly closed", "iniciado_en": "...", "finalizado_en": "...", "duracion_ms": 3123 }
  ]
}
```

Si el destino no tiene ninguna ruta activa vinculada (`destino_rutas`), `POST /api/ejecuciones`
responde `400`:

```json
{ "mensaje": "El destino no tiene rutas activas vinculadas" }
```

## Estado del proyecto

Implementado: `GET /api/test`; CRUD completo de `destinos`, `rutas`, `exclusiones`; vínculo
`ruta_exclusiones`; vínculo `destino_rutas`; ejecuciones de respaldo (disparo, historial,
detalle/polling).

Pendiente: `programaciones` (respaldos por cron) — la tabla existe en `tablas.sql`, sin modelo
ni endpoints.
