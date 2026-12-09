package main

import "testing"

func TestParsearContabilidad(t *testing.T) {
	casos := []struct {
		nombre   string
		linea    string
		ok       bool
		tipo     string
		usuario  string
		router   int64 // 0 = sin router
		sesion   string
		duracion int64 // -1 = sin duración
		causa    string
		origen   string
	}{
		{"start", "1795291478\tStart\tadmin%20red\t192.0.2.10\trc-7-2\t192.0.2.10\t198.51.100.4\t81a00001\t\t",
			true, "Start", "admin red", 7, "81a00001", -1, "", "198.51.100.4"},
		{"stop con duración y causa", "1795291478\tStop\tadmin\t192.0.2.10\trc-7-2\t192.0.2.10\t198.51.100.4\t81a00001\t125\tUser-Request",
			true, "Stop", "admin", 7, "81a00001", 125, "User-Request", "198.51.100.4"},
		{"interim", "1795291478\tInterim-Update\tadmin\t192.0.2.10\trc-7-2\t\t\t81a00002\t60\t",
			true, "Interim-Update", "admin", 7, "81a00002", 60, "", ""},
		{"reinicio sin usuario", "1795291478\tAccounting-On\t\t192.0.2.10\trc-12-1\t192.0.2.10\t\t\t\t",
			true, "Accounting-On", "", 12, "", -1, "", ""},
		{"cliente que no es del panel", "1795291478\tStart\tadmin\t192.0.2.10\totro\t\t\ts1\t\t",
			true, "Start", "admin", 0, "s1", -1, "", ""},
		{"tipo desconocido", "1795291478\tAlive\tadmin\t192.0.2.10\trc-7-2\t\t\ts1\t\t", false, "", "", 0, "", -1, "", ""},
		{"start sin sesión", "1795291478\tStart\tadmin\t192.0.2.10\trc-7-2\t\t\t\t\t", false, "", "", 0, "", -1, "", ""},
		{"stop sin usuario", "1795291478\tStop\t\t192.0.2.10\trc-7-2\t\t\ts1\t5\t", false, "", "", 0, "", -1, "", ""},
		{"duración no numérica", "1795291478\tStop\tadmin\t192.0.2.10\trc-7-2\t\t\ts1\tmucho\t", false, "", "", 0, "", -1, "", ""},
		{"duración negativa", "1795291478\tStop\tadmin\t192.0.2.10\trc-7-2\t\t\ts1\t-3\t", false, "", "", 0, "", -1, "", ""},
		{"fecha no válida", "ayer\tStart\tadmin\t192.0.2.10\trc-7-2\t\t\ts1\t\t", false, "", "", 0, "", -1, "", ""},
		{"campos de menos", "1795291478\tStart\tadmin", false, "", "", 0, "", -1, "", ""},
	}
	for _, c := range casos {
		v, err := parsearContabilidad(c.linea)
		if (err == nil) != c.ok {
			t.Fatalf("%s: error = %v, se esperaba ok = %v", c.nombre, err, c.ok)
		}
		if !c.ok {
			continue
		}
		if v.Tipo != c.tipo || v.Usuario != c.usuario || v.SesionID != c.sesion || v.Causa != c.causa || v.Origen != c.origen {
			t.Fatalf("%s: %+v", c.nombre, v)
		}
		if (c.router == 0) != (v.RouterID == nil) || (v.RouterID != nil && *v.RouterID != c.router) {
			t.Fatalf("%s: router %v, se esperaba %d", c.nombre, v.RouterID, c.router)
		}
		if (c.duracion < 0) != (v.Duracion == nil) || (v.Duracion != nil && *v.Duracion != c.duracion) {
			t.Fatalf("%s: duración %v, se esperaba %d", c.nombre, v.Duracion, c.duracion)
		}
	}
}
