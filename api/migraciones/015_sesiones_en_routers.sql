-- Sesiones en los routers, a partir del accounting RADIUS que mandan los
-- MikroTik (Start al entrar, Stop al salir, Accounting-On/Off al reiniciarse).
-- Cada sesión se enlaza, si se encuentra, con el login aceptado que la abrió:
-- así Autenticaciones enseña cuándo salió y cuánto tiempo estuvo conectado.
CREATE TABLE sesiones_router (
    id               bigserial PRIMARY KEY,
    router_id        bigint,
    router_nombre    text NOT NULL DEFAULT '',
    empresa_nombre   text NOT NULL DEFAULT '',
    usuario          text NOT NULL,
    -- Calling-Station-Id: desde dónde entró (la IP del equipo de quien entra).
    origen           text NOT NULL DEFAULT '',
    nas_ip           text NOT NULL DEFAULT '',
    -- Acct-Session-Id: lo pone el router y une el Start con su Stop.
    sesion_id        text NOT NULL,
    entrada          timestamptz NOT NULL,
    salida           timestamptz,
    duracion         integer,
    -- Acct-Terminate-Cause tal cual (User-Request, Lost-Carrier...),
    -- «router_reiniciado» si llegó un Accounting-On/Off con la sesión abierta,
    -- o «sin_cierre» si pasó el plazo sin que llegara el Stop.
    motivo           text NOT NULL DEFAULT '',
    autenticacion_id bigint REFERENCES autenticaciones (id) ON DELETE SET NULL
);

-- Un Start repetido (el router reenvía si no le llega la respuesta) no duplica.
CREATE UNIQUE INDEX sesiones_router_unica ON sesiones_router (router_id, sesion_id, usuario);
-- Cada login aceptado se enlaza, como mucho, con una sesión.
CREATE UNIQUE INDEX sesiones_router_por_autenticacion ON sesiones_router (autenticacion_id)
    WHERE autenticacion_id IS NOT NULL;
CREATE INDEX sesiones_router_por_entrada ON sesiones_router (entrada);
CREATE INDEX sesiones_router_abiertas ON sesiones_router (router_id) WHERE salida IS NULL;

-- Hasta dónde se ha leído acct.log (igual que registro_posicion).
CREATE TABLE contabilidad_posicion (
    id             integer PRIMARY KEY CHECK (id = 1),
    inodo          bigint NOT NULL,
    desplazamiento bigint NOT NULL
);
