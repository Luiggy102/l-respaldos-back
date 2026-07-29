-- ============================================
-- DESTINOS (hosts SSH o USB)
-- ============================================
CREATE TABLE destinos (
    id            SERIAL PRIMARY KEY,
    nombre        VARCHAR(50) NOT NULL UNIQUE,          -- "art", "env", "lmcm", "lmaster"
    tipo          VARCHAR(10) NOT NULL CHECK (tipo IN ('ssh', 'usb')),
    ssh_usuario   VARCHAR(50),                          -- 'ludwig' (null si es usb)
    host          VARCHAR(100),                         -- ip/hostname (null si es usb)
    ruta_destino  VARCHAR(255),                          -- ej: "/run/media/$USER/LMASTER/~/"
    activo        BOOLEAN NOT NULL DEFAULT true,
    creado_en     TIMESTAMPTZ NOT NULL DEFAULT now(),

    CONSTRAINT chk_destino_tipo CHECK (
        (tipo = 'ssh' AND host IS NOT NULL AND ssh_usuario IS NOT NULL)
        OR
        (tipo = 'usb' AND ruta_destino IS NOT NULL)
    )
);

-- ============================================
-- RUTAS a respaldar
-- ============================================
CREATE TABLE rutas (
    id            SERIAL PRIMARY KEY,
    ruta          VARCHAR(255) NOT NULL,                -- "~/Documents/dev"
    alias         VARCHAR(100),
    activo        BOOLEAN NOT NULL DEFAULT true,
    orden         INT NOT NULL DEFAULT 0,
    creado_en     TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- ============================================
-- EXCLUSIONES (--exclude de rsync)
-- ============================================
CREATE TABLE exclusiones (
    id          SERIAL PRIMARY KEY,
    patron      VARCHAR(100) NOT NULL,                  -- "node_modules", "vendor"
    global      BOOLEAN NOT NULL DEFAULT true,
    creado_en   TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Relación N:N si una exclusión aplica solo a ciertas rutas (cuando global = false)
CREATE TABLE ruta_exclusiones (
    ruta_id       INT NOT NULL REFERENCES rutas(id) ON DELETE CASCADE,
    exclusion_id  INT NOT NULL REFERENCES exclusiones(id) ON DELETE CASCADE,
    PRIMARY KEY (ruta_id, exclusion_id)
);

-- Relación N:N: qué rutas se respaldan a qué destino
CREATE TABLE destino_rutas (
    destino_id  INT NOT NULL REFERENCES destinos(id) ON DELETE CASCADE,
    ruta_id     INT NOT NULL REFERENCES rutas(id) ON DELETE CASCADE,
    PRIMARY KEY (destino_id, ruta_id)
);

CREATE INDEX idx_destino_rutas_ruta ON destino_rutas(ruta_id);

-- ============================================
-- EJECUCIONES (una corrida completa, ej: --raart)
-- ============================================
CREATE TABLE ejecuciones (
    id             SERIAL PRIMARY KEY,
    destino_id     INT NOT NULL REFERENCES destinos(id),
    iniciado_en    TIMESTAMPTZ NOT NULL DEFAULT now(),
    finalizado_en  TIMESTAMPTZ,
    duracion_ms    INT,
    estado         VARCHAR(20) NOT NULL DEFAULT 'en_progreso'
                   CHECK (estado IN ('en_progreso', 'exito', 'error', 'parcial')),
    disparado_por  VARCHAR(20) NOT NULL DEFAULT 'manual'
                   CHECK (disparado_por IN ('manual', 'cron', 'api'))
);

CREATE INDEX idx_ejecuciones_destino ON ejecuciones(destino_id);
CREATE INDEX idx_ejecuciones_fecha ON ejecuciones(iniciado_en DESC);

-- ============================================
-- EJECUCION_ITEMS (una fila por ruta dentro de una ejecución)
-- ============================================
CREATE TABLE ejecucion_items (
    id             SERIAL PRIMARY KEY,
    ejecucion_id   INT NOT NULL REFERENCES ejecuciones(id) ON DELETE CASCADE,
    ruta_id        INT NOT NULL REFERENCES rutas(id),
    estado         VARCHAR(20) NOT NULL DEFAULT 'pendiente'
                   CHECK (estado IN ('pendiente', 'en_progreso', 'ok', 'error')),
    salida         TEXT,                                 -- outStr del rsync
    error_msg      TEXT,
    iniciado_en    TIMESTAMPTZ,
    finalizado_en  TIMESTAMPTZ,
    duracion_ms    INT
);

CREATE INDEX idx_ejecucion_items_ejecucion ON ejecucion_items(ejecucion_id);
CREATE INDEX idx_ejecucion_items_ruta ON ejecucion_items(ruta_id);

-- ============================================
-- PROGRAMACIONES (opcional: respaldos automáticos vía cron, No usado)
-- ============================================
CREATE TABLE programaciones (
    id          SERIAL PRIMARY KEY,
    destino_id  INT NOT NULL REFERENCES destinos(id) ON DELETE CASCADE,
    cron_expr   VARCHAR(50) NOT NULL,                    -- "0 3 * * *"
    activo      BOOLEAN NOT NULL DEFAULT true,
    creado_en   TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_programaciones_destino ON programaciones(destino_id);
