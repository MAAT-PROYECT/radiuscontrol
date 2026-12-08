-- Historial de sesiones del panel: cuándo entró cada operador, cuándo salió y
-- por qué se cerró la sesión. La tabla sesiones solo guarda las abiertas; al
-- cerrarse, la fila se borra y el disparador anota aquí la salida.
CREATE TABLE historial_sesiones (
    sesion_id   bigint PRIMARY KEY,
    operador    text NOT NULL,
    ip          text NOT NULL,
    entrada     timestamptz NOT NULL,
    salida      timestamptz,
    -- cerrada, inactividad, caducada, revocada, clave_cambiada,
    -- acceso_de_emergencia, operador_suspendido, operador_eliminado u otro.
    motivo      text,
    cerrada_por text
);

CREATE INDEX historial_sesiones_por_entrada ON historial_sesiones (entrada DESC);
CREATE INDEX historial_sesiones_por_salida ON historial_sesiones (salida);

-- Quien borra sesiones deja el motivo en la transacción con
-- set_config('rc.motivo_cierre', ..., true) y, si la cierra otra persona,
-- su usuario en rc.cerrada_por. Sin motivo, una sesión vencida es «caducada».
CREATE FUNCTION historial_sesion_abierta() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    INSERT INTO historial_sesiones (sesion_id, operador, ip, entrada)
    SELECT NEW.id, o.usuario, NEW.ip, NEW.creada FROM operadores o WHERE o.id = NEW.operador_id
    ON CONFLICT (sesion_id) DO NOTHING;
    RETURN NEW;
END;
$$;

CREATE FUNCTION historial_sesion_cerrada() RETURNS trigger LANGUAGE plpgsql AS $$
DECLARE
    razon text := nullif(current_setting('rc.motivo_cierre', true), '');
BEGIN
    IF razon IS NULL THEN
        razon := CASE WHEN OLD.expira <= now() THEN 'caducada' ELSE 'otro' END;
    END IF;
    UPDATE historial_sesiones
    SET salida = CASE WHEN razon = 'caducada' THEN least(now(), OLD.expira) ELSE now() END,
        motivo = razon,
        cerrada_por = nullif(current_setting('rc.cerrada_por', true), '')
    WHERE sesion_id = OLD.id AND salida IS NULL;
    RETURN OLD;
END;
$$;

CREATE TRIGGER sesiones_historial_alta AFTER INSERT ON sesiones
    FOR EACH ROW EXECUTE FUNCTION historial_sesion_abierta();

CREATE TRIGGER sesiones_historial_baja AFTER DELETE ON sesiones
    FOR EACH ROW EXECUTE FUNCTION historial_sesion_cerrada();

-- Las sesiones abiertas al aplicar la migración entran ya en el historial.
INSERT INTO historial_sesiones (sesion_id, operador, ip, entrada)
SELECT s.id, o.usuario, s.ip, s.creada FROM sesiones s JOIN operadores o ON o.id = s.operador_id;
