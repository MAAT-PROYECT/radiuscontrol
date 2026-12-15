# RadiusControl

Plataforma para sustituir MikroTik User Manager por FreeRADIUS en la autenticación
administrativa de routers MikroTik (WinBox, SSH y WebFig). Incluye un panel web para
administrar los routers, sus secretos RADIUS, los usuarios y quién puede entrar a cada
router.

Versión 1.2. Desarrollado por MAAT.

## Cómo funciona

FreeRADIUS es quien autentica. El panel guarda lo que quieres (routers, usuarios, accesos)
y genera con ello la configuración de FreeRADIUS:

1. Guardas un cambio en el panel.
2. A los dos segundos la API genera la configuración, y el propio FreeRADIUS la valida.
3. Si es válida, se activa y FreeRADIUS la carga. Si no, sigue la anterior y el panel
   muestra el motivo.
4. El firewall del servidor abre o cierra el puerto RADIUS según los routers activos.

FreeRADIUS no consulta la API ni la base de datos para autenticar: si ambas caen, sigue
funcionando con la última configuración cargada.

## Qué se puede hacer desde el panel

El panel tiene tema oscuro por omisión y tema claro, y se puede usar desde el teléfono. Su
icono (un escudo con cerradura, RiShieldKeyholeFill de react-icons) sale en la pestaña del
navegador y al guardarlo en la pantalla de inicio del móvil. Las ventanas tienen el ancho
justo para lo que llevan: estrechas para avisos y formularios de uno o dos campos, medianas
para los formularios normales y para los avisos que traen comandos de varias líneas (las
líneas para el MikroTik se parten por los espacios, nunca a mitad de una IP o del secreto),
anchas para Cambios masivos y la más ancha para la ficha del router, donde el secreto en uso
se lee entero en una línea; en el teléfono ocupan el ancho de la pantalla y el secreto salta
de línea dentro de su campo.

En el ordenador, el menú de la izquierda es una franja estrecha de iconos que deja todo el
ancho al contenido. Al pasar el ratón por encima (o al recorrerlo con el tabulador) se
despliega con una animación suave con los nombres de las secciones, el estado de FreeRADIUS y del firewall y la
versión, por encima de la pantalla y sin moverla, que se oscurece un poco detrás de él; al quitar el ratón se vuelve a plegar,
también después de elegir una sección con un clic. Los grupos de secciones se separan con una
raya y la opción bajo el ratón se rellena de azul y se levanta un poco.
Plegado, el estado se ve con dos puntos de color y un punto amarillo sobre «Actualización»
avisa de que hay cambios por instalar. En el teléfono el menú sigue siendo la fila de
secciones de arriba.

En la barra superior hay un filtro
por router, que afecta a Inicio, Routers y Autenticaciones, y un botón para volver a pedir
los datos.

Las pantallas van al grano: cada una abre con una línea que dice qué es, y la explicación
completa está en el icono «?» que hay al lado (también junto al título de cada bloque de
Seguridad). Los estados se marcan con un punto de color (verde activo, gris suspendido,
rojo bloqueado o rechazado) en lugar de etiquetas repetidas en cada fila.

En todas las tablas:

- **Acciones de cada fila**, a la vista y sin menú: el botón «Editar» y, a su lado, un icono
  por acción con su nombre al pasar el ratón (rotar secreto, restablecer contraseña,
  suspender o activar, desbloquear, retirar el doble factor, eliminar). Eliminar va
  separado por una raya, se pone en rojo al pasar el ratón y siempre pide confirmación.
  Todos se alcanzan con Tab.
- **Mover columnas**: arrastra un encabezado y suéltalo donde quieras la columna (con el
  teclado, Alt + flecha izquierda o derecha sobre el encabezado). Al pasar el ratón por un
  encabezado aparece a su izquierda un asa (⋮⋮) que indica que se puede arrastrar.
- **Ancho de columna**: tira de la raya del borde derecho del encabezado (el cursor cambia
  a ↔). Doble clic en esa raya devuelve la columna a su ancho automático; con el teclado,
  Tab hasta la raya y flecha izquierda o derecha. Lo que no cabe en una columna estrecha se
  corta con «…». En Autenticaciones, en escritorio, la tabla se ajusta sola al ancho de la
  pantalla sin barra horizontal: Salida, Router, Empresa y «Grupo o motivo» ceden sitio y
  cortan su texto con «…» (completo al pasar el ratón); una columna estirada a mano conserva
  su ancho aunque la tabla deje de caber. En el teléfono la tabla se desplaza de lado.
- **Ordenar**: pulsa un encabezado para ordenar por esa columna; otra pulsación invierte
  el sentido. En Autenticaciones y en el registro de actividad, que están paginados,
  ordena el servidor sobre todos los registros, no solo sobre la página a la vista.
- **Agrupar** (en Routers, Usuarios MikroTik y Autenticaciones): el selector «Agrupar»,
  junto a los filtros, reparte las filas en bloques con un encabezado y su número de
  elementos. El orden por columna se aplica dentro de cada bloque. En Autenticaciones,
  que está paginada, agrupa el servidor sobre todos los registros y pagina por grupos:
  cada página trae todos sus grupos, cada uno con sus 5 últimas autenticaciones.
- **Ocultar columnas** (en todas las tablas): el icono de columnas, en el rincón derecho
  del encabezado de cada tabla, abre una casilla por columna; siempre queda al menos una a
  la vista y «Mostrar todas» las devuelve. Con columnas ocultas, el icono se pone azul con
  un punto. El icono va pegado a la derecha, así que en el teléfono se ve aunque la tabla
  se desplace. En Autenticaciones el botón «Columnas» está junto a «Agrupar» y dice cuántas
  se ven (por ejemplo «7/10»).
- **Se recuerda en cada navegador**: el orden de las columnas, su ancho, las columnas ocultas
  y el orden de las filas se guardan en el navegador y siguen igual al recargar, al cerrar
  la sesión y al volver a entrar. «Restablecer columnas, anchos y orden», bajo la tabla,
  devuelve todo eso a como venía (las columnas ocultas se devuelven con «Mostrar todas»).
  En Autenticaciones también se recuerda la agrupación elegida, aunque se abra otra pestaña.

### Inicio

- Autenticaciones y rechazos de las últimas 24 horas, routers activos y usuarios activos.
  Los sondeos sin clave (ver Autenticaciones) no cuentan en ninguna estadística. Cada
  cuadro lleva a su pantalla al pulsarlo: Autenticaciones, Autenticaciones ya filtrada por
  «Rechazados», Routers y Usuarios MikroTik.
- Gráfico de logins aceptados y rechazados de la última hora, de las últimas 12 o de las
  últimas 24: un pico de rechazos delata a alguien o algo reintentando.
- Los últimos intentos, quién entra más, a quién se rechaza más, desde qué dirección y por
  qué motivo. Si la dirección tiene una descripción puesta, se muestra junto a ella. Si no
  hubo ningún rechazo en 24 horas, esas tres listas vacías se juntan en un solo aviso verde.
- Una tabla por router con sus redes, sus logins del día y el último login aceptado, paginada:
  5 por página de entrada, y se puede elegir 10, 20, 50, 100 o todos (se recuerda mientras
  dure la sesión del navegador). Ordenar por una columna ordena todos los routers, no solo
  los de la página.

### Routers

- Alta, edición, suspensión y baja. Cada router se identifica por la dirección de origen
  de sus paquetes y pertenece a una empresa. Dos routers no pueden compartir dirección.
- Un secreto RADIUS por router, generado por el panel o introducido si ya existía. Al
  crearlo se muestra junto con las líneas para pegar en el MikroTik.
- Al editar un router, un administrador puede ver el secreto en uso (en su propia fila, a
  todo el ancho, con botón para copiarlo) y escribir uno nuevo debajo que lo sustituya. Cada consulta del secreto queda en el registro de actividad. También
  se puede rotar por uno aleatorio con un clic.
- **Acceso por router**:
  - *Manejo general*: entran todos los usuarios activos, cada uno con su grupo.
  - *Restringido*: solo entran los usuarios que elijas, cada uno con el permiso que le
    des en ese router (`full`, `write`, `read` u otro grupo).
- **Cambios masivos**: dar o quitar acceso a varios usuarios, o cambiar el modo, en todos
  los routers, en los de una empresa o en una selección.
- **Exigir Message-Authenticator** (marcado por omisión): FreeRADIUS solo acepta las
  peticiones de ese router si vienen firmadas con su secreto. Un router que lo tiene
  desmarcado se señala en la tabla con «Sin Message-Authenticator».
- Buscador por nombre, empresa o red; filtros por empresa, tipo de acceso y estado; y orden
  por cualquier columna.
- **Agrupar** por empresa o por estado actual: cada grupo lleva un encabezado con su número
  de routers, y el orden de las columnas se aplica dentro de cada grupo. La elección se
  recuerda durante la sesión.

### Usuarios MikroTik

- Las personas que entran a los routers. Cada una tiene su grupo general.
- Alta, edición, suspensión y baja.
- La contraseña la escribes tú o la genera el sistema, tanto al crear el usuario como al
  restablecerla. Al guardar se muestra para copiarla.
- Al editar un usuario, un administrador puede ver la contraseña en uso y escribir una
  nueva que la sustituya. Cada consulta queda en el registro de actividad.
- Buscador por usuario o nombre, filtros por grupo y estado, y orden por cualquier columna.
- **Agrupar** por grupo de RouterOS (primero `full`, `write` y `read`, luego los propios) o
  por estado actual, igual que en Routers.

### Autenticaciones

- Cada intento de login que FreeRADIUS aceptó o rechazó: fecha, usuario, router, empresa,
  dirección desde la que entró, método y grupo o motivo del rechazo.
- Buscador, filtro rápido por resultado (todos, aceptados, rechazados) y paginación. Los
  rechazos van marcados en rojo con su motivo.
- **Salida y tiempo conectado** de cada login aceptado, a partir del accounting RADIUS
  (1813/udp) que envía el router: un aviso al abrirse la sesión de WinBox, SSH o WebFig y
  otro al cerrarse, con la duración y el motivo (cerró la sesión, conexión perdida, por
  inactividad...). Si la sesión termina el mismo día que empezó, la salida muestra solo la
  hora (la fecha ya está en la primera columna). Mientras sigue abierta, la salida dice
  «Abierta» y el tiempo va contando. Si el router se reinicia con sesiones abiertas, se cierran como «Router
  reiniciado»; si en 7 días no llega el aviso de salida, quedan como «Sin cierre». Una
  raya significa que el router no envió accounting de esa sesión. RADIUS no da un
  identificador común al login y a su sesión: se emparejan por router, usuario, origen y
  hora. Las sesiones se conservan lo mismo que las autenticaciones.
- Las direcciones se copian con un clic.
- **Agrupar** por router, por empresa, por usuario o por resultado. Se ven todos los
  grupos a la vez, cada uno con sus 5 últimas autenticaciones, y la paginación cuenta
  grupos. El encabezado de cada bloque dice cuántos registros tiene en total y cuántos se
  ven; «Ver 25 más» bajo el bloque trae las siguientes de ese grupo y «Ver menos» lo
  devuelve a 5. La agrupación elegida se recuerda en el navegador.
- **Peticiones descartadas**: si FreeRADIUS tira sin responder las peticiones de un router
  dado de alta (porque el secreto del router no coincide con el del panel, o porque no
  envía Message-Authenticator y se le exige), aparece un aviso aquí y en Inicio con el
  router, la dirección, cuántas peticiones y qué hacer. Solo cuentan las de routers del
  panel: lo que viene de direcciones no registradas lo para antes el firewall. El aviso
  de un router se quita solo en cuanto ese router vuelve a autenticar (aceptado o
  rechazado), porque eso demuestra que el secreto ya coincide; si no, dura 24 horas.
- **Sondeos sin clave**: al abrir una conexión SSH, antes de pedir la contraseña, RouterOS
  manda a RADIUS una petición con la contraseña vacía. Se rechaza como siempre, pero se
  registra aparte como «Sondeo sin clave»: no sale en «Todos», no cuenta como rechazo en
  Inicio y se ve con el filtro «Sondeos». Una contraseña equivocada que no está vacía sigue
  siendo un rechazo normal.
- **Orígenes con nombre**: a la dirección desde la que entra un sistema (un servidor de
  respaldos, la oficina, el monitoreo) se le puede poner una descripción, que aparece bajo
  la dirección. Se pone con el lápiz que hay junto a cada dirección, o por redes enteras
  en Configuración.

### Configuración

Organizada en pestañas, que se recuerdan mientras dure la sesión: **Estado** (para todos),
y **Accesos**, **Mantenimiento** y **Migración** (solo administradores).

- **Accesos al servidor**: quién puede llegar a la web del panel (443) y al SSH, gestionado
  de forma gráfica. Las reglas cargadas a mano en el servidor se muestran y no se tocan.
- **Orígenes con nombre**: la lista de direcciones y redes con su descripción. Si una
  dirección cae en varias redes, vale la descripción de la más pequeña.
- **Estado**: lo guardado en el panel, lo aplicado, lo que FreeRADIUS tiene cargado y lo
  que el firewall deja pasar, con sus huellas para comprobar que coinciden. Las redes que
  el firewall deja pasar se despliegan al pulsar su número.
- **Limpieza de registros**: conservación configurable, limpieza programada, limpieza de
  emergencia por disco lleno y vaciado a petición.
- **Migrar a otro servidor**: «Descargar base de datos» baja un archivo cifrado con toda la
  base, para instalar RadiusControl en otro servidor con los mismos datos. Ver
  [Migrar a otro servidor](#migrar-a-otro-servidor).

### Actualización

- Apartado propio en el menú, solo para administradores. Muestra la versión instalada, los
  cambios publicados en el repositorio que todavía no están instalados y el resultado de
  la última actualización.
- «Buscar actualizaciones» comprueba en el momento si hay cambios nuevos; «Actualizar
  ahora» los instala y muestra el avance paso a paso.
- Cuando hay cambios por instalar, el menú lo avisa con su número junto a «Actualización»
  (con el menú plegado, con un punto amarillo sobre el icono).

### Seguridad

Organizada en pestañas, que se recuerdan mientras dure la sesión: **Operadores**,
**Sesiones**, **Historial**, **Bloqueos** y **Actividad**. Una cuenta de solo lectura ve
**Mi cuenta**, **Sesiones** e **Historial** (solo el suyo).

- Operadores del panel con dos roles: administrador y solo lectura.
- Al crear un operador y al restablecer su contraseña se elige entre que **la genere el
  panel** —se muestra una sola vez, con botón de copiar— o **escribirla a mano**. La que se
  escribe a mano pasa por la misma regla que el cambio de contraseña propia (entre 12 y 128
  caracteres) y el servidor no la devuelve: quien la puso ya la sabe, y así no queda en los
  registros. El registro de actividad anota por qué vía se puso («generada» o «manual»),
  nunca la contraseña.
- Verificación en dos pasos (TOTP) con código QR.
- Bloqueo del inicio de sesión tras 4 intentos fallidos, por dirección IP y por cuenta,
  con desbloqueo desde el panel. A quien no logra entrar se le responde siempre lo mismo
  («Usuario o contraseña incorrectos»): no se le dice si hay un bloqueo ni cuánto falta.
  El motivo real queda en el registro de actividad.
- Con la sesión abierta, repetir mal la contraseña cinco veces (al cambiarla o al quitar la
  verificación en dos pasos) bloquea esas operaciones 15 minutos.
- La contraseña de un usuario MikroTik y el secreto de un router solo los puede ver un
  administrador, y cada consulta queda anotada con quién la hizo y desde dónde.
- Sesiones abiertas a la vista, con cierre individual o de todas las demás. Una sesión se
  cierra sola tras 30 minutos sin actividad y caduca a las 12 horas. Quien vuelve a una
  pestaña abierta después de ese cierre ve «Tu sesión se cerró tras 30 minutos sin
  actividad», aunque el servidor la hubiera cerrado antes por su cuenta: el historial
  guarda el hash del token de cada sesión (nunca el token) para reconocerla.
- Historial de sesiones: cuándo entró y cuándo salió cada operador, desde qué dirección,
  cuánto tiempo estuvo conectado y por qué terminó la sesión (cerró él, 30 minutos sin
  actividad, caducó, la cerró otro operador —con su nombre—, cambio de contraseña, acceso
  de emergencia, operador suspendido o eliminado). Las sesiones abiertas aparecen como
  «Abierta» y su tiempo sigue contando. La salida la anota un disparador de PostgreSQL al
  borrarse la sesión, así que no se escapa ninguna forma de cierre. Se conserva lo mismo
  que el registro de actividad y se vacía con él.
- Registro de actividad: accesos, intentos fallidos y cada cambio, con quién y desde dónde.
  El detalle de cada evento se lee en frases («Sin doble factor», «De 5780920 a 21d06a5»).

## Cómo se guardan las credenciales

| Credencial | Cómo se guarda |
|---|---|
| Contraseñas del panel | Hash Argon2id |
| Contraseñas de usuarios MikroTik | El hash NT (lo que usa FreeRADIUS) y la propia contraseña (para consultarla desde el panel), ambos cifrados con AES-256-GCM |
| Secretos RADIUS de los routers | Cifrados con AES-256-GCM |
| Secreto de la verificación en dos pasos | Cifrado con AES-256-GCM |

La clave de cifrado vive fuera de la base de datos, en `despliegue/secrets/`. Un volcado
de la base sin esa clave no contiene nada utilizable. Los secretos RADIUS no se pueden
guardar como hash porque el protocolo necesita su valor original.

Las contraseñas de los usuarios MikroTik son recuperables por decisión de diseño, para
poder consultarlas desde el panel: quien tenga a la vez la base y la clave de cifrado
puede leerlas. Las contraseñas de los operadores del panel no: de esas solo existe su hash.

En el repositorio no hay ninguna contraseña ni clave: los secretos se generan al instalar,
en `despliegue/secrets/`, que queda fuera de git. El archivo `despliegue/.env` solo lleva
la dirección del panel y la del servidor; hay un ejemplo en `despliegue/.env.example`.

## ⚡ Instalación rápida (one-liner)

En un servidor Debian o Ubuntu, como root:

```
curl -fsSL https://raw.githubusercontent.com/MAAT-PROYECT/radiuscontrol/main/install.sh -o /root/install-radiuscontrol.sh && bash /root/install-radiuscontrol.sh
```

Descarga el repositorio en `/root/radiuscontrol`, instala Docker si falta, genera los
secretos, levanta los servicios y deja activos los agentes de firewall y de actualización.
Al terminar muestra la dirección del panel y la contraseña inicial de `admin`, una sola
vez; después la borra del disco.

Ejecutar la misma línea en un servidor que ya tiene RadiusControl lo pone al día sin
regenerar secretos ni credenciales.

### Firewall: lo mínimo, el resto lo decides tú

El instalador no impone la seguridad del servidor. Solo hace lo imprescindible:

- Instala y activa UFW, porque los puertos RADIUS (1812/udp para los logins y 1813/udp
  para el accounting) se abren y se cierran solos,
  únicamente para las redes de los routers que des de alta en el panel.
- Antes de activarlo, abre el SSH solo para la conexión desde la que estás instalando,
  para no dejarte fuera.
- Si UFW ya estaba activo, no toca ninguna regla existente.

El panel (443) no se abre a nadie por omisión. Ábrelo con tu propia regla:

```
ufw allow from 192.0.2.0/24 to any port 443 proto tcp
```

O indica la red al instalar, y el instalador la abre por ti:

```
curl -fsSL https://raw.githubusercontent.com/MAAT-PROYECT/radiuscontrol/main/install.sh -o /root/install-radiuscontrol.sh && RED_GESTION=192.0.2.0/24 bash /root/install-radiuscontrol.sh
```

Una vez dentro del panel, los accesos al 443 y al SSH se gestionan desde
Configuración → Accesos al servidor.

### Instalación paso a paso

```
git clone https://github.com/MAAT-PROYECT/radiuscontrol.git /root/radiuscontrol
cd /root/radiuscontrol/despliegue
RED_GESTION=192.0.2.0/24 ./instalar.sh
```

### Publicar el panel con un dominio, detrás de un proxy

El panel se puede publicar con un dominio propio y un certificado válido detrás de un proxy
inverso: Nginx Proxy Manager, Caddy, Traefik o cualquier otro. No hay que configurar nada en
RadiusControl.

1. En el proxy, apunta el dominio a `https://<IP del servidor>:443`. El certificado del
   servidor es interno, así que el proxy no debe verificarlo (en Nginx Proxy Manager es lo
   normal).
2. Abre el 443 del servidor a la dirección del proxy, en Configuración → Accesos al servidor.
3. Entra por el dominio.

El panel responde por cualquier nombre: puedes cambiar de dominio o de proxy sin tocar el
servidor. Si el proxy se conecta pidiendo un nombre concreto, el servidor le emite al
momento un certificado interno para ese nombre.

**La dirección de quien entra.** El proxy le pasa al panel la IP real de cada persona, que
es la que aparece en la actividad y la que cuenta para el bloqueo por intentos fallidos. Se
toma de `X-Real-IP` (o, si no viene, de `X-Forwarded-For`), y solo se acepta de los orígenes
que tienen permitido el 443 en el firewall, gestionados desde el panel o cargados a mano. Dar
paso al proxy en Accesos al servidor basta: el agente de firewall le pasa la lista a la web
en menos de un minuto (la web se reinicia un par de segundos). Sin esto, todos los que
entraran por el proxy compartirían su IP, y cuatro intentos fallidos de cualquiera
bloquearían a todos.

Un origen sin paso al 443 no puede declarar otra IP: el panel anota la suya. Quien sí tiene
paso, aunque no sea un proxy, podría escribir la cabecera a mano y aparecer con otra IP; el
bloqueo por cuenta le sigue afectando igual.

## Conectar un router MikroTik

1. En el panel, crea el router con su dirección o red de origen y su empresa.
2. El panel muestra una sola vez las líneas para pegar en el terminal del router:

   ```
   /radius add service=login address=<IP del servidor> secret="<secreto>" comment="RadiusControl"
   /user aaa set use-radius=yes accounting=yes
   ```

   `accounting=yes` hace que el router avise de cuándo termina cada sesión (en RouterOS
   viene activado de serie); sin él, Autenticaciones no puede enseñar la salida ni el
   tiempo conectado.

3. Crea el usuario en Usuarios MikroTik. El grupo que le des (`full`, `write`, `read` u
   otro) debe existir en el router.
4. Entra al router por WinBox o SSH con ese usuario. El intento aparece en Autenticaciones.

Deja siempre una cuenta local en el router: si el servidor RADIUS no responde, es la única
forma de entrar.

### Sondeos al abrir SSH

Todo cliente SSH (PuTTY, Oxidized, un script) abre la conexión preguntando al router qué
formas de entrar admite. RouterOS convierte esa pregunta en una petición RADIUS con la
contraseña vacía, antes de que el usuario escriba la suya. Por eso cada login por SSH
genera dos peticiones casi a la vez: el sondeo y el login de verdad.

FreeRADIUS rechaza el sondeo como cualquier contraseña incorrecta, pero RadiusControl lo
reconoce (comprueba si la respuesta se calculó con la contraseña vacía) y lo registra
aparte. Un sondeo nunca da acceso; solo cambia cómo se anota y se cuenta.

### Message-Authenticator

Es la firma que un router añade a cada petición RADIUS, calculada con el secreto
compartido. Exigirla impide que alguien situado entre el router y el servidor falsifique o
altere un login (la vulnerabilidad conocida como BlastRADIUS, de 2024). Las versiones
actuales de RouterOS la envían.

Si un router tiene el secreto correcto y aun así nadie puede entrar, es probable que su
RouterOS no envíe la firma. Lo correcto es actualizar el router. Desmarcar «Exigir
Message-Authenticator» en ese router lo deja funcionar sin la firma, pero también sin esa
protección: úsalo solo como último recurso.

### Si un router no consigue autenticar

1. **Mira el aviso «Peticiones descartadas»** en Inicio o en Autenticaciones. Si el router
   aparece ahí, sus peticiones llegan pero FreeRADIUS las tira, y el aviso dice por qué:
   - *El secreto no coincide*: copia el secreto en uso desde Routers, Editar, al router, o
     escribe el del router como secreto nuevo.
   - *Falta Message-Authenticator*: ver el apartado anterior.
2. **Si no aparece en el aviso ni en Autenticaciones**, sus peticiones no llegan a
   FreeRADIUS: casi siempre es que salen por una dirección que no está en sus redes de
   origen (un NAT u otra salida a internet), y el firewall las para. Añade esa dirección
   al router. Para averiguarla, en el servidor:
   `tcpdump -n -q udp dst port 1812` mientras alguien intenta entrar al router.

## Qué se instala

| Pieza | Qué hace | Dónde corre |
|---|---|---|
| FreeRADIUS 3.2.x | Autentica los logins de los routers (1812/udp) y recibe su accounting (1813/udp) | Contenedor, red del servidor |
| API | Guarda los datos y genera la configuración | Contenedor, solo accesible en local |
| PostgreSQL 16 | Base de datos | Contenedor, sin puerto publicado |
| Web | Panel (443) con certificado interno | Contenedor, red del servidor |
| Agente de firewall | Mantiene las reglas de UFW que gestiona el panel | Servicio del servidor |
| Agente de actualización | Busca e instala versiones nuevas a petición | Servicio del servidor |

El certificado del panel es autofirmado: el navegador avisa la primera vez. El panel solo
atiende por HTTPS; el puerto 80 no escucha.

## Actualizaciones

El servidor busca cada 30 minutos si hay cambios nuevos en este repositorio. Cuando los
hay, el panel lo avisa en el menú, junto a «Actualización», y en el menú de usuario. Nunca
se instalan solas: las lanza un administrador desde el apartado Actualización con
«Actualizar ahora». El proceso:

1. Comprueba que la versión es la última publicada y posterior a la instalada.
2. Guarda y verifica un respaldo de la base, los secretos y el entorno en `/root/backups/`.
3. Construye la versión nueva. Si no construye, sigue la anterior.
4. Instala y comprueba que la API, FreeRADIUS y la web responden.
5. Si algo no responde, vuelve sola a la versión anterior.

Se conservan los cinco últimos respaldos.

Tras una actualización, los navegadores cargan el panel nuevo solos, sin recargar a mano: la
página se comprueba con el servidor cada vez que se abre, y el código y los estilos llevan
en el nombre una huella que cambia con cada versión, así que nunca se mezclan con los viejos
(por eso se pueden guardar en caché un año).

## Migrar a otro servidor

Para llevar RadiusControl a otro servidor con todo lo que tiene: routers, usuarios,
empresas, operadores con sus contraseñas y doble factor, ajustes, orígenes, actividad e
historial de autenticaciones.

1. **En el servidor actual**, en Configuración, «Descargar base de datos». Pide tu
   contraseña y una frase de al menos 12 caracteres. Descarga
   `radiuscontrol-migracion-AAAAMMDD-HHMM.rcm`.
2. **Sube el archivo al servidor nuevo**, a `/root`:
   `scp radiuscontrol-migracion-….rcm root@servidor-nuevo:/root/`
3. **Instala indicando el archivo**:

   ```
   curl -fsSL https://raw.githubusercontent.com/MAAT-PROYECT/radiuscontrol/main/install.sh -o /root/install-radiuscontrol.sh
   RESTAURAR=/root/radiuscontrol-migracion-….rcm bash /root/install-radiuscontrol.sh
   ```

   Pide la frase, restaura la base y arranca. No hay contraseña inicial: se entra con los
   mismos usuarios del servidor anterior.
4. **Abre el panel y el 1812** como en cualquier instalación (ver «Firewall»). Las redes de
   los routers ya están dadas de alta, así que el agente abre el 1812 y el 1813 solo.
5. **En cada router**, cambia la dirección del servidor RADIUS a la del servidor nuevo. El
   secreto es el mismo. Hasta que lo cambies, el router sigue usando el servidor anterior,
   así que puedes hacerlo de uno en uno.
6. **Borra el archivo** `.rcm` de tu equipo y del servidor nuevo cuando termines.

Por qué el archivo va cifrado: los secretos de los routers y las contraseñas de los
usuarios se guardan cifrados con una clave maestra propia de cada instalación. Sin esa
clave, una copia de la base no sirve en otro servidor, así que el archivo la lleva
dentro. Por eso se protege con la frase (Argon2id y AES-256-GCM): quien tenga el archivo
sin la frase no puede leer nada. La descarga queda en la actividad del panel.

Condiciones:

- El servidor nuevo debe estar vacío. Si ya tiene datos, el instalador se detiene. Con
  `REEMPLAZAR_BASE=si` los sustituye, después de guardar un respaldo en `/root/backups/`.
- La versión del servidor nuevo debe ser igual o más nueva que la del archivo. Si el
  archivo viene de una versión más nueva, el instalador lo indica: actualiza primero.
- Para instalar sin preguntas, la frase puede ir en `RESTAURAR_FRASE`. Ten en cuenta que
  queda en el historial del shell.

## Operación

| Necesidad | Orden en el servidor |
|---|---|
| Recuperar el acceso de administrador | `docker exec radiuscontrol-api radiuscontrol operador-emergencia admin` |
| Desbloquear una dirección IP, o todas | `docker exec radiuscontrol-api radiuscontrol desbloquear-ip todas` |
| Ver el estado de los servicios | `cd /root/radiuscontrol/despliegue && docker compose ps` |
| Ver el agente de firewall | `journalctl -u radiuscontrol-firewall` |
| Ver el agente de actualización | `journalctl -u radiuscontrol-actualizar` |
| Instalar en un servidor nuevo con los datos de otro | `RESTAURAR=/root/archivo.rcm bash /root/install-radiuscontrol.sh` (ver [Migrar a otro servidor](#migrar-a-otro-servidor)) |
| Ejecutar las pruebas | `cd /root/radiuscontrol/despliegue && ./probar.sh` |

Las reglas de UFW con los comentarios `radiuscontrol`, `radiuscontrol-panel` y
`radiuscontrol-ssh` las gestiona el panel: no las añadas ni las borres a mano, porque el
agente las repone o las quita en un minuto como mucho.

## Pruebas

`despliegue/probar.sh` ejecuta más de 260 pruebas de extremo a extremo en el propio
servidor: usa la API como lo haría el panel y verifica el resultado con logins RADIUS
reales contra FreeRADIUS y con las reglas reales de UFW. Crea sus propios datos, con su
propia cuenta, y los borra al terminar. La evidencia queda solo en el servidor, en `/root/radiuscontrol-evidencias/` (accesible solo
para root y fuera de la carpeta del repositorio, porque lleva datos reales); otra carpeta
con `RC_EVIDENCIAS=/ruta bash probar.sh`.

## Límites conocidos

- Hay una sola instancia de FreeRADIUS. Una segunda, en otra máquina, está pendiente.
- El importador desde User Manager está pendiente: los routers y usuarios se dan de alta
  en el panel.
- La instalación en un servidor recién creado y el camino del instalador con UFW
  desactivado no se han probado todavía en una máquina limpia.
- Un SSH abierto con un perfil de aplicación de UFW (`ufw allow OpenSSH`) no se reconoce
  como regla de SSH en Accesos al servidor.
- Mover columnas arrastrando no funciona en pantallas táctiles; ordenar pulsando el
  encabezado sí.
- El buscador de Autenticaciones busca por la dirección de origen, no por la descripción
  que se le haya puesto.
- La contraseña de un usuario MikroTik creado antes de la versión que permite consultarla
  no se puede recuperar: hay que ponerle una nueva para poder verla después.
- El panel solo registra autenticaciones. No lleva contabilidad RADIUS (sesiones, tráfico
  ni tiempo de conexión) y no sondea los routers: «activo» significa dado de alta y sin
  suspender, no que el router esté encendido.
- La API se conecta a PostgreSQL con el usuario administrador de la base. La base no
  publica ningún puerto; pasar a un usuario con menos privilegios está pendiente.
- Las dependencias de la web tienen avisos conocidos en vite y react-router que no afectan
  al panel instalado (servidor de desarrollo y renderizado en servidor, que no se usan);
  corregirlos exige un salto de versión mayor, pendiente.

## Estructura del repositorio

| Carpeta | Contenido |
|---|---|
| `api/` | API en Go y sus migraciones de base de datos |
| `web/` | Panel en React y TypeScript |
| `despliegue/` | Docker Compose, instalador, pruebas y los dos agentes del servidor |
| `docs/` | [Especificación original](docs/especificacion.md), con el orden de entregas |
| `install.sh` | Instalación rápida |
| `AGENTS.md` | Reglas de trabajo para los asistentes de programación que tocan el código |

Tecnologías: FreeRADIUS 3.2.x, Go 1.26, React + TypeScript + Tailwind, PostgreSQL 16 y
Docker Compose.
