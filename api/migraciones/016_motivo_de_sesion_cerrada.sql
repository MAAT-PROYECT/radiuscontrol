-- El historial guarda el hash del token de cada sesión (el hash, nunca el
-- token) para que, cuando alguien vuelve con la cookie de una sesión que ya se
-- cerró, el panel pueda decirle por qué: si el barrido del servidor la cerró
-- por inactividad antes de que volviera, la fila de sesiones ya no existe y sin
-- esto solo se podía responder «Sesión no iniciada o caducada».
ALTER TABLE historial_sesiones ADD COLUMN token_hash bytea;

CREATE INDEX historial_sesiones_por_token ON historial_sesiones (token_hash) WHERE token_hash IS NOT NULL;

CREATE OR REPLACE FUNCTION historial_sesion_abierta() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    INSERT INTO historial_sesiones (sesion_id, operador, ip, entrada, token_hash)
    SELECT NEW.id, o.usuario, NEW.ip, NEW.creada, NEW.token_hash FROM operadores o WHERE o.id = NEW.operador_id
    ON CONFLICT (sesion_id) DO NOTHING;
    RETURN NEW;
END;
$$;

-- Las sesiones abiertas al aplicar la migración también lo tienen.
UPDATE historial_sesiones h SET token_hash = s.token_hash FROM sesiones s WHERE s.id = h.sesion_id;
