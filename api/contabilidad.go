package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5"
)

// Accounting RADIUS: los avisos que manda el router al abrirse y cerrarse una
// sesión de WinBox, SSH o WebFig (Start, Stop), mientras sigue abierta
// (Interim-Update) y al reiniciarse (Accounting-On/Off). FreeRADIUS los anota
// en acct.log (ver despliegue/freeradius/rc_registro.mod) y aquí se leen de
// forma incremental, como el registro de autenticaciones, para mantener la
// tabla sesiones_router.

type AvisoContabilidad struct {
	Fecha    time.Time
	Tipo     string // Start, Stop, Interim-Update, Accounting-On, Accounting-Off
	Usuario  string
	IP       string
	RouterID *int64
	NASIP    string
	Origen   string
	SesionID string
	Duracion *int64 // Acct-Session-Time, en segundos
	Causa    string // Acct-Terminate-Cause
}

const camposContabilidad = 10

// Una sesión sin Stop pasado este plazo deja de contarse como abierta: el
// router pudo perder el aviso o haber dejado de mandar accounting.
const plazoSinCierre = 7 * 24 * time.Hour

var tiposContabilidad = map[string]bool{
	"Start": true, "Stop": true, "Interim-Update": true, "Accounting-On": true, "Accounting-Off": true,
}

// parsearContabilidad interpreta una línea de acct.log.
func parsearContabilidad(linea string) (*AvisoContabilidad, error) {
	c := strings.Split(linea, "\t")
	if len(c) != camposContabilidad {
		return nil, fmt.Errorf("se esperaban %d campos y hay %d", camposContabilidad, len(c))
	}
	epoca, err := strconv.ParseInt(c[0], 10, 64)
	if err != nil {
		return nil, fmt.Errorf("fecha no válida: %q", c[0])
	}
	if !tiposContabilidad[c[1]] {
		return nil, fmt.Errorf("tipo de aviso no válido: %q", c[1])
	}
	v := &AvisoContabilidad{
		Fecha:    time.Unix(epoca, 0).UTC(),
		Tipo:     c[1],
		Usuario:  descodificar(c[2]),
		IP:       c[3],
		NASIP:    c[5],
		Origen:   descodificar(c[6]),
		SesionID: descodificar(c[7]),
		Causa:    c[9],
	}
	if c[8] != "" {
		d, err := strconv.ParseInt(c[8], 10, 64)
		if err != nil || d < 0 {
			return nil, fmt.Errorf("duración no válida: %q", c[8])
		}
		v.Duracion = &d
	}
	// El nombre corto del cliente lo genera el compilador: rc-<router>-<red>.
	if p := strings.Split(descodificar(c[4]), "-"); len(p) == 3 && p[0] == "rc" {
		if id, err := strconv.ParseInt(p[1], 10, 64); err == nil {
			v.RouterID = &id
		}
	}
	// Start, Stop e Interim-Update necesitan usuario y sesión; los de
	// reinicio solo el router.
	if v.Tipo != "Accounting-On" && v.Tipo != "Accounting-Off" && (v.Usuario == "" || v.SesionID == "") {
		return nil, fmt.Errorf("aviso %s sin usuario o sin Acct-Session-Id", v.Tipo)
	}
	return v, nil
}

// aplicarAviso refleja un aviso en sesiones_router.
func aplicarAviso(ctx context.Context, tx pgx.Tx, v *AvisoContabilidad, router, empresa string) error {
	switch v.Tipo {
	case "Start", "Interim-Update":
		// Un Interim-Update de una sesión cuyo Start se perdió la da de alta con
		// la entrada que se deduce de su duración.
		entrada := v.Fecha
		if v.Tipo == "Interim-Update" && v.Duracion != nil {
			entrada = v.Fecha.Add(-time.Duration(*v.Duracion) * time.Second)
		}
		_, err := tx.Exec(ctx, `INSERT INTO sesiones_router
			(router_id, router_nombre, empresa_nombre, usuario, origen, nas_ip, sesion_id, entrada)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
			ON CONFLICT (router_id, sesion_id, usuario) DO NOTHING`,
			v.RouterID, router, empresa, v.Usuario, v.Origen, v.NASIP, v.SesionID, entrada)
		return err
	case "Stop":
		// Si el Start no llegó, la sesión se da de alta ya cerrada.
		var duracion *int64
		entrada := v.Fecha
		if v.Duracion != nil {
			duracion = v.Duracion
			entrada = v.Fecha.Add(-time.Duration(*v.Duracion) * time.Second)
		}
		_, err := tx.Exec(ctx, `INSERT INTO sesiones_router
			(router_id, router_nombre, empresa_nombre, usuario, origen, nas_ip, sesion_id, entrada, salida, duracion, motivo)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
			ON CONFLICT (router_id, sesion_id, usuario) DO UPDATE SET
				salida = EXCLUDED.salida,
				duracion = COALESCE(EXCLUDED.duracion, GREATEST(0, extract(epoch FROM EXCLUDED.salida - sesiones_router.entrada))::integer),
				motivo = EXCLUDED.motivo
			WHERE sesiones_router.salida IS NULL`,
			v.RouterID, router, empresa, v.Usuario, v.Origen, v.NASIP, v.SesionID, entrada, v.Fecha, duracion, v.Causa)
		return err
	default: // Accounting-On / Accounting-Off: el router se reinició.
		if v.RouterID == nil {
			return nil
		}
		_, err := tx.Exec(ctx, `UPDATE sesiones_router SET salida = $2,
				duracion = GREATEST(0, extract(epoch FROM $2 - entrada))::integer, motivo = 'router_reiniciado'
			WHERE router_id = $1 AND salida IS NULL AND entrada <= $2`, *v.RouterID, v.Fecha)
		return err
	}
}

// cargarContabilidad lee las líneas nuevas de acct.log y las aplica junto con
// la posición nueva, en una sola transacción.
func (a *App) cargarContabilidad(ctx context.Context) error {
	ruta := filepath.Join(a.cfg.DirRegistro, "acct.log")
	f, err := os.Open(ruta)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return err
	}
	var inodo int64
	if st, ok := info.Sys().(*syscall.Stat_t); ok {
		inodo = int64(st.Ino)
	}
	var inodoPrevio, desde int64
	err = a.db.QueryRow(ctx, `SELECT inodo, desplazamiento FROM contabilidad_posicion WHERE id = 1`).Scan(&inodoPrevio, &desde)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return err
	}
	// Archivo distinto o más corto que lo ya leído: se empieza desde el principio.
	if inodoPrevio != inodo || info.Size() < desde {
		desde = 0
	}
	if info.Size() == desde {
		return nil
	}
	const trozo = 4 << 20
	buf := make([]byte, min(int64(trozo), info.Size()-desde))
	n, err := f.ReadAt(buf, desde)
	if err != nil && !errors.Is(err, io.EOF) {
		return err
	}
	buf = buf[:n]
	fin := bytes.LastIndexByte(buf, '\n')
	if fin < 0 {
		return nil // Todavía no hay una línea completa.
	}
	buf = buf[:fin+1]

	var avisos []*AvisoContabilidad
	for _, linea := range strings.Split(strings.TrimSuffix(string(buf), "\n"), "\n") {
		v, err := parsearContabilidad(linea)
		if err != nil {
			log.Printf("accounting: línea descartada: %v", err)
			continue
		}
		avisos = append(avisos, v)
	}

	posicion := desde + int64(len(buf))
	err = pgx.BeginFunc(ctx, a.db, func(tx pgx.Tx) error {
		nombres := map[int64][2]string{}
		filas, err := tx.Query(ctx, `SELECT r.id, r.nombre, COALESCE(e.nombre, '')
			FROM routers r LEFT JOIN empresas e ON e.id = r.empresa_id`)
		if err != nil {
			return err
		}
		for filas.Next() {
			var id int64
			var nombre, empresa string
			if err := filas.Scan(&id, &nombre, &empresa); err != nil {
				filas.Close()
				return err
			}
			nombres[id] = [2]string{nombre, empresa}
		}
		filas.Close()
		if err := filas.Err(); err != nil {
			return err
		}
		for _, v := range avisos {
			var router, empresa string
			if v.RouterID != nil {
				router, empresa = nombres[*v.RouterID][0], nombres[*v.RouterID][1]
			}
			if err := aplicarAviso(ctx, tx, v, router, empresa); err != nil {
				return err
			}
		}
		_, err = tx.Exec(ctx, `INSERT INTO contabilidad_posicion (id, inodo, desplazamiento) VALUES (1, $1, $2)
			ON CONFLICT (id) DO UPDATE SET inodo = EXCLUDED.inodo, desplazamiento = EXCLUDED.desplazamiento`,
			inodo, posicion)
		return err
	})
	if err != nil {
		return err
	}
	return a.rotarContabilidad(ctx, ruta, inodo, posicion, info.Size())
}

// rotarContabilidad vacía acct.log cuando ya está todo cargado y pasa del
// tamaño de rotación (el mismo que el registro de autenticaciones).
func (a *App) rotarContabilidad(ctx context.Context, ruta string, inodo, posicion, tamano int64) error {
	if posicion != tamano || tamano <= tamanoRotacion {
		return nil
	}
	info, err := os.Stat(ruta)
	if err != nil {
		return err
	}
	if st, ok := info.Sys().(*syscall.Stat_t); ok && int64(st.Ino) != inodo {
		return nil
	}
	if info.Size() != tamano {
		return nil
	}
	if err := os.Truncate(ruta, 0); err != nil {
		return err
	}
	_, err = a.db.Exec(ctx, `UPDATE contabilidad_posicion SET desplazamiento = 0 WHERE id = 1`)
	return err
}

// enlazarSesiones une cada sesión reciente sin enlazar con el login aceptado
// que la abrió: mismo router y usuario, poco antes de la entrada (el Start
// llega justo después del Access-Accept), y de entre los que encajan, el del
// mismo origen y el más cercano en el tiempo. RADIUS no da un identificador
// común al login y al accounting, así que esto es lo más fiable que hay.
//
// Espera 10 s desde la entrada: el login llega antes que el Start, pero lo
// carga otro bucle (bucleRegistro); sin la espera la sesión se quedaría con un
// login anterior del mismo usuario.
func (a *App) enlazarSesiones(ctx context.Context) error {
	filas, err := a.db.Query(ctx, `SELECT id FROM sesiones_router
		WHERE autenticacion_id IS NULL AND router_id IS NOT NULL
		  AND entrada > now() - interval '15 minutes' AND entrada < now() - interval '10 seconds'
		ORDER BY entrada`)
	if err != nil {
		return err
	}
	var ids []int64
	for filas.Next() {
		var id int64
		if err := filas.Scan(&id); err != nil {
			filas.Close()
			return err
		}
		ids = append(ids, id)
	}
	filas.Close()
	if err := filas.Err(); err != nil {
		return err
	}
	// Una por una: así dos sesiones nunca se quedan con el mismo login.
	for _, id := range ids {
		if _, err := a.db.Exec(ctx, `UPDATE sesiones_router s SET autenticacion_id = (
				SELECT x.id FROM autenticaciones x
				WHERE x.resultado = 'aceptado' AND x.router_id = s.router_id AND x.usuario = s.usuario
				  AND x.fecha BETWEEN s.entrada - interval '2 minutes' AND s.entrada + interval '30 seconds'
				  AND NOT EXISTS (SELECT 1 FROM sesiones_router y WHERE y.autenticacion_id = x.id)
				ORDER BY (x.origen = s.origen) DESC, abs(extract(epoch FROM x.fecha - s.entrada)), x.id
				LIMIT 1)
			WHERE s.id = $1 AND s.autenticacion_id IS NULL`, id); err != nil {
			return err
		}
	}
	return nil
}

// marcarSinCierre deja de dar por abiertas las sesiones sin Stop pasado el plazo.
func (a *App) marcarSinCierre(ctx context.Context) error {
	_, err := a.db.Exec(ctx, `UPDATE sesiones_router SET motivo = 'sin_cierre'
		WHERE salida IS NULL AND motivo = '' AND entrada < now() - make_interval(secs => $1)`,
		plazoSinCierre.Seconds())
	return err
}

func (a *App) bucleContabilidad(ctx context.Context) {
	for {
		if err := a.cargarContabilidad(ctx); err != nil {
			log.Printf("accounting: %v", err)
		}
		if err := a.enlazarSesiones(ctx); err != nil {
			log.Printf("accounting: enlazar sesiones: %v", err)
		}
		if err := a.marcarSinCierre(ctx); err != nil {
			log.Printf("accounting: sesiones sin cierre: %v", err)
		}
		time.Sleep(2 * time.Second)
	}
}
