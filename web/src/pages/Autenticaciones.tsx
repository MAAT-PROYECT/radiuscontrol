import { Pencil } from "lucide-react";
import * as React from "react";
import { useSearchParams } from "react-router-dom";
import {
  Ayuda,
  Card,
  Copiable,
  EstadoVacio,
  Input,
  MenuColumnas,
  Paginacion,
  Punto,
  Select,
  Table,
  Td,
  Th,
  ThOrden,
  useColumnasOcultas,
  useOrden,
} from "@/components/ui";
import { ModalOrigen, type BorradorOrigen } from "@/components/Origenes";
import { BotonVaciar } from "@/components/Vaciar";
import { api, type Autenticacion, type PaginaAutenticaciones } from "@/lib/api";
import { cn, duracion, duracionSegundos, fecha, hora, mismoDia, motivoLegible, motivoSalidaRouter } from "@/lib/utils";
import { useApp } from "../contexto";
import { AvisoDescartes } from "@/components/AvisoDescartes";
import { useFiltro } from "../filtro";

const filtros = [
  { valor: "", texto: "Todos", punto: "" },
  { valor: "aceptado", texto: "Aceptados", punto: "bg-success" },
  { valor: "rechazado", texto: "Rechazados", punto: "bg-destructive" },
  { valor: "sondeo", texto: "Sondeos", punto: "bg-muted-foreground" },
];

type Agrupacion = "" | "router" | "empresa" | "usuario" | "resultado";

// Nombres de las columnas en el orden del thead, para el menú «Columnas».
const COLUMNAS = ["Fecha", "Resultado", "Usuario", "Salida", "Tiempo conectado", "Router", "Empresa", "Entró desde", "Método", "Grupo o motivo"];
const CLAVE_AGRUPAR = "rc-tabla:autenticaciones:agrupar";
// Al agrupar: filas que trae cada grupo y cuántas más añade «Ver más» (igual que porGrupo en la API).
const POR_GRUPO = 5;
const MAS_POR_GRUPO = 25;

// Valor del campo por el que se agrupa y cómo se titula su bloque.
function claveGrupo(a: Autenticacion, agrupar: Agrupacion) {
  return agrupar === "router" ? a.router : agrupar === "empresa" ? a.empresa : agrupar === "usuario" ? a.usuario : a.resultado;
}
const nombreResultado: Record<string, string> = { aceptado: "Aceptados", rechazado: "Rechazados", sondeo: "Sondeos sin clave" };
function tituloGrupo(valor: string, agrupar: Agrupacion) {
  if (agrupar === "resultado") return nombreResultado[valor] ?? valor;
  if (valor) return valor;
  return agrupar === "router" ? "Router desconocido" : agrupar === "empresa" ? "Sin empresa" : "Sin usuario";
}

// Salida de la sesión que abrió un login aceptado, según el accounting del
// router. Sin accounting enlazado no se sabe: raya. Los rechazos no tienen sesión.
function salidaSesion(a: Autenticacion) {
  if (a.resultado !== "aceptado") return null;
  switch (a.sesion) {
    case "cerrada":
      // Fecha y motivo en una línea, para que la fila no crezca.
      return (
        <span
          className="flex items-baseline gap-2 [justify-content:safe_center]"
          title={[fecha(a.salida), a.motivo_salida ? motivoSalidaRouter(a.motivo_salida) : ""].filter(Boolean).join(" · ")}
        >
          {/* El mismo día que la entrada basta la hora: la fecha ya está en su columna. */}
          <span className="shrink-0 text-muted-foreground">{a.salida ? (mismoDia(a.fecha, a.salida) ? hora(a.salida) : fecha(a.salida)) : "—"}</span>
          {a.motivo_salida && <span className="min-w-0 truncate font-sans text-xs text-muted-foreground/80">{motivoSalidaRouter(a.motivo_salida)}</span>}
        </span>
      );
    case "abierta":
      return <Punto className="text-[13px]" tono="success">Abierta</Punto>;
    case "sin_cierre":
      return (
        <span className="font-sans text-muted-foreground" title="El router no avisó de la salida en 7 días">
          Sin cierre
        </span>
      );
    default:
      return (
        <span className="text-muted-foreground" title="El router no envió el accounting de esta sesión">
          —
        </span>
      );
  }
}

function tiempoSesion(a: Autenticacion, ahora: string | undefined) {
  if (a.resultado !== "aceptado") return null;
  if (a.sesion === "cerrada" && a.duracion !== undefined) return duracionSegundos(a.duracion);
  if (a.sesion === "abierta" && a.sesion_entrada && ahora) return duracion(a.sesion_entrada, ahora);
  return <span className="text-muted-foreground">—</span>;
}

export default function Autenticaciones() {
  const { avisarError, operador } = useApp();
  const admin = operador?.rol === "administrador";
  const [borrador, setBorrador] = React.useState<BorradorOrigen | null>(null);
  const { routerId } = useFiltro();
  const [datos, setDatos] = React.useState<PaginaAutenticaciones | null>(null);
  // Inicio enlaza aquí con ?resultado=rechazado para abrir ya filtrado.
  const [parametros] = useSearchParams();
  const [resultado, setResultado] = React.useState(() => {
    const r = parametros.get("resultado") ?? "";
    return r === "aceptado" || r === "rechazado" || r === "sondeo" ? r : "";
  });
  const [buscar, setBuscar] = React.useState("");
  const [pagina, setPagina] = React.useState(1);
  const [tamano, setTamano] = React.useState(25);
  const lista = datos?.autenticaciones;
  // La tabla está paginada: la ordena el servidor. Por omisión, lo más reciente primero.
  type Campo = "fecha" | "resultado" | "usuario" | "router" | "empresa" | "origen" | "metodo" | "detalle";
  const { orden, ordenarPor } = useOrden<Campo>("fecha", "autenticaciones-datos", false);
  const [ocultas, setOcultas] = useColumnasOcultas("autenticaciones");
  const ordenar = (campo: Campo) => {
    ordenarPor(campo);
    setPagina(1);
  };

  // Agrupar: el servidor pagina por grupos y cada grupo trae sus últimas filas;
  // «Ver más» pide más de ese grupo. Se recuerda en el navegador, como las columnas.
  const [agrupar, setAgrupar] = React.useState<Agrupacion>(() => {
    try {
      const v = localStorage.getItem(CLAVE_AGRUPAR);
      return v === "router" || v === "empresa" || v === "usuario" || v === "resultado" ? v : "";
    } catch {
      return "";
    }
  });
  // Filas pedidas por cada grupo con «Ver más»; se olvidan al cambiar de agrupación o de filtro.
  const [limites, setLimites] = React.useState<Record<string, number>>({});
  const cambiarAgrupar = (v: Agrupacion) => {
    setAgrupar(v);
    setPagina(1);
    setLimites({});
    try {
      localStorage.setItem(CLAVE_AGRUPAR, v);
    } catch {
      // Sin almacenamiento: vale hasta recargar.
    }
  };
  // Bloques consecutivos de la página a la vista, con el total de cada grupo.
  const bloques = React.useMemo(() => {
    if (!lista || lista.length === 0) return [];
    if (agrupar === "") return [{ clave: "todos", titulo: null as string | null, total: 0, filas: lista }];
    const totales = new Map((datos?.grupos ?? []).map((g) => [g.valor, g.total]));
    const salida: { clave: string; titulo: string | null; total: number; filas: Autenticacion[] }[] = [];
    for (const a of lista) {
      const valor = claveGrupo(a, agrupar);
      const ultimo = salida[salida.length - 1];
      if (ultimo && ultimo.clave === valor) ultimo.filas.push(a);
      else salida.push({ clave: valor, titulo: tituloGrupo(valor, agrupar), total: totales.get(valor) ?? 0, filas: [a] });
    }
    return salida;
  }, [lista, agrupar, datos]);

  // Al cambiar de router se vuelve a la primera página.
  React.useEffect(() => {
    setPagina(1);
  }, [routerId]);
  // Otro filtro, otros grupos: los «Ver más» de antes ya no valen.
  React.useEffect(() => {
    setLimites({});
  }, [resultado, buscar, routerId]);

  const cargar = React.useCallback(
    async (avisar: boolean) => {
      try {
        const q = new URLSearchParams({ pagina: String(pagina), tamano: String(tamano) });
        if (resultado) q.set("resultado", resultado);
        if (buscar.trim()) q.set("buscar", buscar.trim());
        if (routerId !== null) q.set("router", String(routerId));
        q.set("orden", orden.campo);
        q.set("dir", orden.asc ? "asc" : "desc");
        if (agrupar) q.set("agrupar", agrupar);
        if (agrupar && Object.keys(limites).length > 0) q.set("limites", JSON.stringify(limites));
        const r = await api<PaginaAutenticaciones>("GET", `/autenticaciones?${q}`, undefined, { auto: !avisar });
        setDatos(r);
        // El servidor corrige una página que ya no existe.
        if (r.pagina !== pagina) setPagina(r.pagina);
      } catch (e) {
        if (avisar) avisarError(e);
      }
    },
    [resultado, buscar, routerId, pagina, tamano, orden, agrupar, limites, avisarError],
  );

  React.useEffect(() => {
    const espera = window.setTimeout(() => cargar(true), 250);
    // Solo la primera página se refresca sola: en las demás, las filas se
    // moverían bajo el cursor mientras se leen.
    const t = pagina === 1 ? window.setInterval(() => cargar(false), 5000) : undefined;
    return () => {
      window.clearTimeout(espera);
      if (t !== undefined) window.clearInterval(t);
    };
  }, [cargar, pagina]);

  return (
    <div className="space-y-4">
      <div className="flex flex-wrap items-center justify-between gap-x-6 gap-y-3">
        <p className="min-w-0 max-w-4xl flex-1 basis-80 text-sm text-muted-foreground">
          Cada intento de login a los routers, en hora de Ecuador.{" "}
          <Ayuda>
            Cada intento de login que FreeRADIUS aceptó o rechazó, en hora de Ecuador. La primera página se actualiza sola. Los paquetes de
            orígenes no autorizados o con secreto incorrecto no aparecen aquí: FreeRADIUS los descarta sin responder.
          </Ayuda>
        </p>
        <BotonVaciar
          registro="autenticaciones"
          onHecho={() => {
            setPagina(1);
            cargar(true);
          }}
        />
      </div>

      <div className="grid grid-cols-2 gap-2 sm:flex sm:flex-wrap">
        <Input
          className="col-span-2 w-full sm:max-w-xs"
          placeholder="Buscar usuario, router, empresa o IP"
          aria-label="Buscar"
          value={buscar}
          onChange={(e) => {
            setBuscar(e.target.value);
            setPagina(1);
          }}
        />
        <div className="col-span-2 flex w-full flex-wrap rounded-md border bg-card p-0.5 sm:w-auto" role="group" aria-label="Resultado">
          {filtros.map((f) => (
            <button
              key={f.valor}
              type="button"
              aria-pressed={resultado === f.valor}
              onClick={() => {
                setResultado(f.valor);
                setPagina(1);
              }}
              className={cn(
                "flex items-center gap-1.5 rounded px-3 py-1 font-mono text-xs font-medium transition-colors focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring",
                resultado === f.valor ? "bg-primary text-primary-foreground" : "text-muted-foreground hover:text-foreground",
              )}
            >
              {f.punto && <span className={cn("size-1.5 rounded-full", resultado === f.valor ? "bg-current" : f.punto)} />}
              {f.texto}
            </button>
          ))}
        </div>
        <Select className="col-span-2 w-full sm:w-auto" aria-label="Agrupar" value={agrupar} onChange={(e) => cambiarAgrupar(e.target.value as Agrupacion)}>
          <option value="">Sin agrupar</option>
          <option value="router">Por router</option>
          <option value="empresa">Por empresa</option>
          <option value="usuario">Por usuario</option>
          <option value="resultado">Por resultado</option>
        </Select>
        <MenuColumnas className="col-span-2 w-full sm:w-auto" columnas={COLUMNAS} ocultas={ocultas} onCambiar={setOcultas} />
      </div>

      <AvisoDescartes />

      {/* Visor de registros: fondo de consola, letra monoespaciada y los
          rechazos señalados en rojo para que salten a la vista. */}
      <Card className="overflow-hidden bg-consola">
        <Table id="autenticaciones" ordenLocal={false} ocultas={ocultas} className="text-[13px] [&_td]:px-3 [&_th]:px-3 [&_th]:text-center">
          <thead>
            <tr>
              <ThOrden campo="fecha" orden={orden} onOrden={ordenar}>
                Fecha
              </ThOrden>
              <ThOrden campo="resultado" orden={orden} onOrden={ordenar}>
                Resultado
              </ThOrden>
              <ThOrden campo="usuario" orden={orden} onOrden={ordenar}>
                Usuario
              </ThOrden>
              <Th encoge className="lg:w-[15%]" title="Cuándo terminó la sesión en el router, según el accounting que envía">Salida</Th>
              <Th>Tiempo conectado</Th>
              <ThOrden encoge className="lg:w-[20%]" campo="router" orden={orden} onOrden={ordenar}>
                Router
              </ThOrden>
              <ThOrden encoge className="lg:w-[8%]" campo="empresa" orden={orden} onOrden={ordenar}>
                Empresa
              </ThOrden>
              <ThOrden campo="origen" orden={orden} onOrden={ordenar}>
                Entró desde
              </ThOrden>
              <ThOrden campo="metodo" orden={orden} onOrden={ordenar}>
                Método
              </ThOrden>
              <ThOrden encoge className="lg:w-[12%]" campo="detalle" orden={orden} onOrden={ordenar}>
                Grupo o motivo
              </ThOrden>
            </tr>
          </thead>
          {lista?.length === 0 && (
            <tbody>
              <tr>
                <Td colSpan={COLUMNAS.length} className="font-sans text-sm">
                  <EstadoVacio titulo="No hay autenticaciones que coincidan." />
                </Td>
              </tr>
            </tbody>
          )}
          {bloques.map((b, i) => (
            <tbody key={`${i}-${b.clave}`}>
              {b.titulo !== null && (
                <tr className="hover:!bg-transparent">
                  <Td colSpan={COLUMNAS.length} className="bg-muted/40 py-2 font-sans">
                    <span className="text-sm font-semibold">{b.titulo}</span>
                    <span className="ml-2 font-mono text-xs text-muted-foreground">
                      {b.total} en total{b.total > b.filas.length ? `, las ${b.filas.length} últimas a la vista` : ""}
                    </span>
                  </Td>
                </tr>
              )}
              {b.filas.map((a) => {
              const rechazado = a.resultado === "rechazado";
              const sondeo = a.resultado === "sondeo";
              return (
                <tr key={a.id} className={cn(rechazado && "shadow-[inset_2px_0_0_hsl(var(--destructive))]")}>
                  <Td className="whitespace-nowrap py-1.5 tabular-nums text-muted-foreground text-center">{fecha(a.fecha)}</Td>
                  <Td className="whitespace-nowrap py-1.5 text-center">
                    {sondeo ? (
                      <Punto className="text-[13px]" tono="muted" title="Petición con la contraseña vacía: el cliente SSH la envía al abrir la conexión, antes del login">Sondeo</Punto>
                    ) : (
                      <Punto className="text-[13px]" tono={rechazado ? "destructive" : "success"}>{rechazado ? "Rechazado" : "Aceptado"}</Punto>
                    )}
                  </Td>
                  <Td className="py-1.5 font-semibold text-center">
                    <span className="mx-auto block max-w-[14rem] truncate" title={a.usuario}>
                      {a.usuario || "—"}
                    </span>
                  </Td>
                  <Td encoge className="whitespace-nowrap py-1.5 tabular-nums text-center lg:w-[15%]">{salidaSesion(a)}</Td>
                  <Td className="whitespace-nowrap py-1.5 tabular-nums text-center">{tiempoSesion(a, datos?.ahora)}</Td>
                  <Td encoge className="whitespace-nowrap py-1.5 text-center lg:w-[20%]">
                    {/* Nombre e IP en una línea: filas de una sola altura. */}
                    <div className="flex items-baseline gap-2 [justify-content:safe_center]">
                      <span className="min-w-0 max-w-[13rem] truncate font-sans" title={a.router || a.nas_identifier || undefined}>
                        {a.router || a.nas_identifier || "—"}
                      </span>
                      {/* Si no cabe, se encoge antes la IP que el nombre del router. */}
                      <Copiable flotante texto={a.ip_origen} className="min-w-0 shrink-[4] overflow-hidden text-xs text-muted-foreground" />
                    </div>
                  </Td>
                  <Td encoge className="py-1.5 font-sans text-center lg:w-[8%]">
                    <span className="mx-auto block max-w-[12rem] truncate" title={a.empresa || undefined}>
                      {a.empresa || "—"}
                    </span>
                  </Td>
                  <Td className="whitespace-nowrap py-1.5 text-center">
                    {/* pl-[22px] compensa el botón de copiar (18 px + 4 de hueco) para que la
                        IP quede centrada; el lápiz flota a la derecha y no ocupa sitio. */}
                    <div className={cn("group/origen relative inline-flex items-baseline gap-1", a.origen && "pl-[22px]")}>
                      <Copiable texto={a.origen} />
                      {a.origen_nombre && (
                        <span className="max-w-[10rem] truncate font-sans text-xs text-muted-foreground" title={a.origen_nombre}>
                          {a.origen_nombre}
                        </span>
                      )}
                      {admin && a.origen && (
                        <button
                          type="button"
                          onClick={() => setBorrador({ red: a.origen, nombre: a.origen_nombre, fija: true })}
                          aria-label={a.origen_nombre ? `Cambiar la descripción de ${a.origen}` : `Poner una descripción a ${a.origen}`}
                          title={a.origen_nombre ? "Cambiar la descripción" : "Poner una descripción a esta dirección"}
                          className="absolute left-full top-1/2 -translate-y-1/2 rounded p-0.5 text-muted-foreground opacity-0 transition-opacity group-hover/origen:opacity-100 [@media(hover:none)]:opacity-60 hover:text-foreground hover:opacity-100 focus-visible:opacity-100 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
                        >
                          <Pencil className="size-3.5" aria-hidden="true" />
                        </button>
                      )}
                    </div>
                  </Td>
                  <Td className="whitespace-nowrap py-1.5 text-center">{a.metodo || "—"}</Td>
                  <Td encoge className="py-1.5 text-center lg:w-[12%]">
                    {sondeo ? (
                      <span className="mx-auto block max-w-[18rem] truncate font-sans text-muted-foreground" title="Contraseña vacía al abrir la conexión. No es un intento fallido.">
                        Contraseña vacía al abrir la conexión. No es un intento fallido.
                      </span>
                    ) : rechazado ? (
                      <span className="mx-auto block max-w-[18rem] truncate font-semibold text-destructive" title={`${motivoLegible(a.motivo)} (${a.motivo})`}>
                        {motivoLegible(a.motivo)}
                      </span>
                    ) : (
                      <span className="mx-auto block max-w-[18rem] truncate" title={a.grupo || undefined}>
                        {a.grupo || "—"}
                      </span>
                    )}
                  </Td>
                </tr>
              );
              })}
              {b.titulo !== null && (b.total > b.filas.length || b.filas.length > POR_GRUPO) && (
                <tr className="hover:!bg-transparent">
                  <Td colSpan={COLUMNAS.length} className="py-1.5 font-sans">
                    {/* A la izquierda, bajo el título: en el móvil la tabla es más ancha que la pantalla. */}
                    <div className="sticky left-3 flex w-fit items-center gap-4 text-xs">
                      {b.total > b.filas.length && (
                        <button
                          type="button"
                          onClick={() => setLimites((l) => ({ ...l, [b.clave]: b.filas.length + MAS_POR_GRUPO }))}
                          className="rounded font-medium text-primary hover:underline focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
                        >
                          Ver {Math.min(MAS_POR_GRUPO, b.total - b.filas.length)} más de {b.titulo}
                        </button>
                      )}
                      {b.filas.length > POR_GRUPO && (
                        <button
                          type="button"
                          onClick={() =>
                            setLimites(({ [b.clave]: _quitado, ...resto }) => resto)
                          }
                          className="rounded text-muted-foreground hover:text-foreground hover:underline focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
                        >
                          Ver menos
                        </button>
                      )}
                    </div>
                  </Td>
                </tr>
              )}
            </tbody>
          ))}
        </Table>
        <Paginacion
          pagina={datos?.pagina ?? 1}
          paginas={datos?.paginas ?? 1}
          total={agrupar ? datos?.total_grupos ?? 0 : datos?.total ?? 0}
          unidad={agrupar ? "grupos" : ""}
          tamano={tamano}
          onPagina={setPagina}
          onTamano={(t) => {
            setTamano(t);
            setPagina(1);
          }}
        />
      </Card>
      <ModalOrigen borrador={borrador} onCerrar={() => setBorrador(null)} onGuardado={() => cargar(true)} />
    </div>
  );
}
