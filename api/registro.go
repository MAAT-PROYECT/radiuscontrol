package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
)

type Autenticacion struct {
	ID            int64     `json:"id"`
	Fecha         time.Time `json:"fecha"`
	Resultado     string    `json:"resultado"`
	Usuario       string    `json:"usuario"`
	IPOrigen      string    `json:"ip_origen"`
	RouterID      *int64    `json:"router_id"`
	Router        string    `json:"router"`
	Empresa       string    `json:"empresa"`
	NASIdentifier string    `json:"nas_identifier"`
	NASIP         string    `json:"nas_ip"`
	Origen        string    `json:"origen"`
	OrigenNombre  string    `json:"origen_nombre"`
	Metodo        string    `json:"metodo"`
	Grupo         string    `json:"grupo"`
	Motivo        string    `json:"motivo"`
	// Sesión que abrió este login, según el accounting del router (ver
	// contabilidad.go): "" si no hay, "abierta", "cerrada" o "sin_cierre".
	Sesion        string     `json:"sesion"`
	SesionEntrada *time.Time `json:"sesion_entrada,omitempty"`
	Salida        *time.Time `json:"salida,omitempty"`
	Duracion      *int64     `json:"duracion,omitempty"`
	MotivoSalida  string     `json:"motivo_salida,omitempty"`
}

// Al agrupar, filas que trae cada grupo si no se pide más, y el máximo que se
// puede pedir para uno («Ver más»).
const (
	porGrupo    = 5
	maxPorGrupo = 500
)

// Las líneas antiguas tienen 11 campos; desde el sondeo SSH, 12.
const camposRegistro = 12

// descodificar deshace el escapado %XX con que FreeRADIUS escribe cada campo.
// RouterOS manda algunos textos (la identidad del router en NAS-Identifier, por
// ejemplo «CORE BAÑOS») en Latin-1, no en UTF-8: un byte suelto como 0xD1 haría
// que PostgreSQL rechace el lote entero y la lectura del registro se quedaría
// atascada en esa línea. Lo que no es UTF-8 válido se lee como Latin-1.
func descodificar(s string) string {
	v, err := url.PathUnescape(s)
	if err != nil {
		v = s
	}
	// PostgreSQL tampoco admite el carácter nulo en un texto.
	v = strings.ReplaceAll(v, "\x00", "")
	if utf8.ValidString(v) {
		return v
	}
	r := make([]rune, 0, len(v))
	for i := 0; i < len(v); i++ {
		r = append(r, rune(v[i]))
	}
	return string(r)
}

// parsearLinea interpreta una línea del registro que escribe FreeRADIUS
// (ver despliegue/freeradius/rc_registro.mod).
func parsearLinea(linea string) (*Autenticacion, error) {
	c := strings.Split(linea, "\t")
	if len(c) != camposRegistro && len(c) != camposRegistro-1 {
		return nil, fmt.Errorf("se esperaban %d campos y hay %d", camposRegistro, len(c))
	}
	epoca, err := strconv.ParseInt(c[0], 10, 64)
	if err != nil {
		return nil, fmt.Errorf("fecha no válida: %q", c[0])
	}
	if c[1] != "aceptado" && c[1] != "rechazado" {
		return nil, fmt.Errorf("resultado no válido: %q", c[1])
	}
	a := &Autenticacion{
		Fecha:         time.Unix(epoca, 0).UTC(),
		Resultado:     c[1],
		Usuario:       descodificar(c[2]),
		IPOrigen:      c[3],
		NASIdentifier: descodificar(c[5]),
		NASIP:         c[6],
		Origen:        descodificar(c[7]),
		Metodo:        c[8],
		Grupo:         descodificar(c[9]),
		Motivo:        descodificar(c[10]),
	}
	// Petición con la contraseña vacía (el «none» con el que abre SSH): se
	// rechazó igual, pero no es un intento fallido de nadie.
	if len(c) == camposRegistro && c[11] == "sondeo" && a.Resultado == "rechazado" {
		a.Resultado = "sondeo"
	}
	// El nombre corto del cliente lo genera el compilador: rc-<router>-<red>.
	if p := strings.Split(descodificar(c[4]), "-"); len(p) == 3 && p[0] == "rc" {
		if id, err := strconv.ParseInt(p[1], 10, 64); err == nil {
			a.RouterID = &id
		}
	}
	return a, nil
}

// cargarRegistro lee del archivo las líneas nuevas desde la posición guardada
// y las inserta junto con la posición nueva, en una sola transacción.
func (a *App) cargarRegistro(ctx context.Context) error {
	ruta := filepath.Join(a.cfg.DirRegistro, "auth.log")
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
	err = a.db.QueryRow(ctx, `SELECT inodo, desplazamiento FROM registro_posicion WHERE id = 1`).
		Scan(&inodoPrevio, &desde)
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

	var nuevas []*Autenticacion
	for _, linea := range strings.Split(strings.TrimSuffix(string(buf), "\n"), "\n") {
		reg, err := parsearLinea(linea)
		if err != nil {
			log.Printf("registro: línea descartada: %v", err)
			continue
		}
		nuevas = append(nuevas, reg)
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
		for _, r := range nuevas {
			if r.RouterID != nil {
				r.Router, r.Empresa = nombres[*r.RouterID][0], nombres[*r.RouterID][1]
			}
			if _, err := tx.Exec(ctx, `INSERT INTO autenticaciones
				(fecha, resultado, usuario, ip_origen, router_id, router_nombre, empresa_nombre,
				 nas_identifier, nas_ip, origen, metodo, grupo, motivo)
				VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)`,
				r.Fecha, r.Resultado, r.Usuario, r.IPOrigen, r.RouterID, r.Router, r.Empresa,
				r.NASIdentifier, r.NASIP, r.Origen, r.Metodo, r.Grupo, r.Motivo); err != nil {
				return err
			}
		}
		_, err = tx.Exec(ctx, `INSERT INTO registro_posicion (id, inodo, desplazamiento) VALUES (1, $1, $2)
			ON CONFLICT (id) DO UPDATE SET inodo = EXCLUDED.inodo, desplazamiento = EXCLUDED.desplazamiento`,
			inodo, posicion)
		return err
	})
	if err != nil {
		return err
	}
	return a.rotarRegistro(ctx, ruta, inodo, posicion, info.Size())
}

// A partir de este tamaño, el archivo del registro se vacía en cuanto está
// leído entero.
const tamanoRotacion = 2 << 20

// rotarRegistro vacía el archivo del registro cuando ya está todo cargado en
// la base, para que no crezca sin límite. tamano es lo que medía al leerlo: si
// FreeRADIUS ha escrito algo desde entonces, se deja para la vuelta siguiente.
func (a *App) rotarRegistro(ctx context.Context, ruta string, inodo, posicion, tamano int64) error {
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
	// Si esto fallara, la vuelta siguiente vería un archivo más corto que lo
	// ya leído y empezaría igualmente desde el principio.
	_, err = a.db.Exec(ctx, `UPDATE registro_posicion SET desplazamiento = 0 WHERE id = 1`)
	return err
}

func (a *App) bucleRegistro(ctx context.Context) {
	for {
		if err := a.cargarRegistro(ctx); err != nil {
			log.Printf("registro: %v", err)
		}
		time.Sleep(2 * time.Second)
	}
}

func (a *App) listarAutenticaciones(w http.ResponseWriter, r *http.Request, _ *Operador) error {
	q := r.URL.Query()
	tamano, _ := strconv.Atoi(q.Get("tamano"))
	if tamano <= 0 || tamano > 100 {
		tamano = 25
	}
	pagina, _ := strconv.Atoi(q.Get("pagina"))
	if pagina < 1 {
		pagina = 1
	}
	resultado := q.Get("resultado")
	if resultado != "" && resultado != "aceptado" && resultado != "rechazado" && resultado != "sondeo" {
		return malo("Filtro de resultado no válido.")
	}
	buscar := strings.TrimSpace(q.Get("buscar"))
	if len(buscar) > largoBuscar {
		return malo("La búsqueda es demasiado larga.")
	}
	// 0 = todos los routers.
	router, _ := strconv.Atoi(q.Get("router"))
	if router < 0 {
		router = 0
	}
	// Orden: solo columnas de esta lista; lo que llega en la URL elige una, nunca se copia.
	ordenSQL, ok := map[string]string{
		"fecha": "id", "resultado": "resultado", "usuario": "lower(usuario)", "router": "lower(router_nombre)",
		"empresa": "lower(empresa_nombre)", "origen": "origen", "metodo": "metodo", "detalle": "lower(grupo)",
	}[q.Get("orden")]
	if !ok {
		ordenSQL = "id"
	}
	sentido := "DESC"
	if q.Get("dir") == "asc" {
		sentido = "ASC"
	}
	// Agrupar: las filas de un mismo grupo salen seguidas (el grupo manda en el
	// orden) y se devuelve cuántas tiene cada grupo en total, no solo en la
	// página. Igual que el orden, solo columnas de esta lista.
	agruparSQL, agrupa := map[string]string{
		"router": "router_nombre", "empresa": "empresa_nombre", "usuario": "usuario", "resultado": "resultado",
	}[q.Get("agrupar")]
	// Sin filtro, los sondeos no salen: se ven solo pidiéndolos.
	const filtro = `(($1 = '' AND resultado <> 'sondeo') OR resultado = $1)
		AND ($2 = '' OR usuario ILIKE '%' || $2 || '%' OR router_nombre ILIKE '%' || $2 || '%'
		     OR empresa_nombre ILIKE '%' || $2 || '%' OR ip_origen LIKE $2 || '%')
		AND ($3 = 0 OR router_id = $3)`

	ctx := r.Context()
	var total int
	if err := a.db.QueryRow(ctx, `SELECT count(*) FROM autenticaciones WHERE `+filtro, resultado, buscar, router).
		Scan(&total); err != nil {
		return err
	}

	// Al agrupar se pagina por grupos, no por filas: cada grupo de la página trae
	// sus últimas filas (porGrupo, o las que pida su «Ver más» en limites), así
	// todos los grupos se ven a la vez aunque uno tenga muchas más que otro.
	grupos := []map[string]any{}
	var valores []string
	var limites []int
	paginado := total
	pedidos := map[string]int{}
	if agrupa {
		if s := q.Get("limites"); s != "" {
			if len(s) > 20000 || json.Unmarshal([]byte(s), &pedidos) != nil {
				return malo("Límites de grupo no válidos.")
			}
		}
		g, err := a.db.Query(ctx, `SELECT `+agruparSQL+`, count(*) FROM autenticaciones WHERE `+filtro+` GROUP BY 1 ORDER BY 1`,
			resultado, buscar, router)
		if err != nil {
			return err
		}
		for g.Next() {
			var valor string
			var n int
			if err := g.Scan(&valor, &n); err != nil {
				g.Close()
				return err
			}
			grupos = append(grupos, map[string]any{"valor": valor, "total": n})
		}
		g.Close()
		if err := g.Err(); err != nil {
			return err
		}
		paginado = len(grupos)
	}
	paginas := (paginado + tamano - 1) / tamano
	if paginas < 1 {
		paginas = 1
	}
	// Una página más allá del final se corrige a la última.
	if pagina > paginas {
		pagina = paginas
	}

	const columnas = `SELECT id, fecha, resultado, usuario, ip_origen, router_id,
		router_nombre, empresa_nombre, nas_identifier, nas_ip, origen, metodo, grupo, motivo,
		COALESCE(nombre_origen(origen), ''),
		(SELECT s.entrada FROM sesiones_router s WHERE s.autenticacion_id = autenticaciones.id),
		(SELECT s.salida FROM sesiones_router s WHERE s.autenticacion_id = autenticaciones.id),
		(SELECT s.duracion::bigint FROM sesiones_router s WHERE s.autenticacion_id = autenticaciones.id),
		COALESCE((SELECT s.motivo FROM sesiones_router s WHERE s.autenticacion_id = autenticaciones.id), '')`
	var filas pgx.Rows
	var err error
	if agrupa {
		desde := min((pagina-1)*tamano, len(grupos))
		hasta := min(pagina*tamano, len(grupos))
		grupos = grupos[desde:hasta]
		for _, gr := range grupos {
			valor := gr["valor"].(string)
			limite := porGrupo
			if n, ok := pedidos[valor]; ok && n > 0 {
				limite = min(n, maxPorGrupo)
			}
			valores = append(valores, valor)
			limites = append(limites, limite)
			gr["limite"] = limite
		}
		filas, err = a.db.Query(ctx, columnas+`
			FROM (SELECT a.*, row_number() OVER (PARTITION BY `+agruparSQL+` ORDER BY `+ordenSQL+` `+sentido+`, id DESC) AS rc_n
			      FROM autenticaciones a WHERE `+filtro+`) AS autenticaciones
			JOIN unnest($4::text[], $5::int[]) AS l(valor, limite) ON l.valor = autenticaciones.`+agruparSQL+`
			WHERE rc_n <= l.limite
			ORDER BY `+agruparSQL+` ASC, rc_n`,
			resultado, buscar, router, valores, limites)
	} else {
		filas, err = a.db.Query(ctx, columnas+`
			FROM autenticaciones WHERE `+filtro+` ORDER BY `+ordenSQL+` `+sentido+`, id DESC LIMIT $4 OFFSET $5`,
			resultado, buscar, router, tamano, (pagina-1)*tamano)
	}
	if err != nil {
		return err
	}
	defer filas.Close()
	lista := []*Autenticacion{}
	for filas.Next() {
		var x Autenticacion
		if err := filas.Scan(&x.ID, &x.Fecha, &x.Resultado, &x.Usuario, &x.IPOrigen, &x.RouterID,
			&x.Router, &x.Empresa, &x.NASIdentifier, &x.NASIP, &x.Origen, &x.Metodo, &x.Grupo, &x.Motivo, &x.OrigenNombre,
			&x.SesionEntrada, &x.Salida, &x.Duracion, &x.MotivoSalida); err != nil {
			return err
		}
		switch {
		case x.SesionEntrada == nil:
		case x.Salida != nil:
			x.Sesion = "cerrada"
		case x.MotivoSalida == "sin_cierre":
			x.Sesion = "sin_cierre"
		default:
			x.Sesion = "abierta"
		}
		lista = append(lista, &x)
	}
	if err := filas.Err(); err != nil {
		return err
	}
	escribirJSON(w, http.StatusOK, map[string]any{
		"autenticaciones": lista, "total": total, "pagina": pagina, "paginas": paginas, "tamano": tamano,
		"grupos": grupos, "total_grupos": paginado, "ahora": time.Now().UTC(),
	})
	return nil
}
