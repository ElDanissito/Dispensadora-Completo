# DECISIONS.md — Bitácora de decisiones

> Registro de decisiones importantes. Cada agente/humano que tome una decisión relevante
> (tecnología, proveedor, diseño, negocio) la anota aquí con **fecha, decisión, razón** y
> alternativas descartadas. Sirve para no re-discutir y para dar contexto a cualquier IA.
> Formato: la más reciente arriba.

---

## ADR-027 · Hoja de imposición para vinilo: un pliego por máquina, sin QRs sueltos de otras máquinas
- **Fecha:** 2026-08-13 · **Autor:** Agente de Software (02) + Daniel.
- **Decisión:** el panel exporta, además del `kit.zip`, una **hoja de imposición en PDF** lista para
  imprenta: `GET /admin/machines/{id}/kit-imposicion.pdf` (sesión de admin, 401 sin ella). Es **un
  pliego de 100 × 32 cm a escala 1:1** con las **6 piezas de ESA máquina** y las **guías de kiss-cut
  en capa aparte**. Layout y medidas exactas en
  [`especificaciones/identidad-visual-v1.md` §8.1](./especificaciones/identidad-visual-v1.md).
  Sigue siendo **capa nueva de admin**: no toca el contrato del token, la conciliación ni `/m/{id}`.
- **Por qué un pliego y no seis archivos:** la imprenta de vinilo **cobra un área mínima por pedido**.
  Seis archivos sueltos son seis mínimos; un pliego es uno. Y el kiss-cut deja los stickers cortados
  por el contorno pero **pegados al respaldo**, así que llegan en una sola lámina que se va despegando.

### NO van QRs sueltos de otras máquinas en el pliego — el racional
Era tentador meter en el pliego los QR de M002, M003… y aprovechar el hueco (el layout deja libre el
40 % de la parte de abajo). Se descarta:
- **El destino del QR puede cambiar.** `grabi.napi.lat` es un dominio **provisional** del piloto
  (ADR-019: `grabi.lat`/`grabi.com.co` para cuando se escale). Un QR impreso es **inmutable**: el día
  que cambie el dominio, cada QR impreso de más es vinilo a la basura.
- **Imprimir es apostar a que la máquina existirá.** Las máquinas se dan de alta de a una y el piloto
  es de **una**. Un QR impreso para una máquina que todavía no existe es inventario muerto, y si el
  `machine_id` termina siendo otro, es peor: un QR válido que apunta a una página inexistente.
- **Coste de equivocarse asimétrico.** Reimprimir un pliego cuesta un mínimo de imprenta. Pegar el QR
  equivocado en una máquina cuesta **ventas perdidas y desconfianza** del cliente que escaneó y no
  pudo comprar. La regla, entonces: **se imprime solo lo que corresponde a la máquina del pliego**, y
  se imprime **cuando la máquina ya existe** en el panel.
- **Consecuencia aceptada:** el hueco libre del pliego se desperdicia. Es el precio de no tener
  papelería que caduque. Si algún día hace falta llenarlo, se llena **duplicando piezas de la MISMA
  máquina** (un QR de repuesto, una placa de recambio), nunca con piezas de otra.

### Color: RGB, no CMYK — a pesar de que se pidió CMYK
- **Se probó CMYK y salió peor.** Sin perfil ICC (son licenciados, no van al repo) la conversión es
  **a ciegas**: `#0A0E0C` sale como 29C/0M/14,5Y/94,5K, que un visor con gestión de color pinta gris
  azulado en vez de casi negro, y el verde `#3BE87F` se vuelve turquesa. Verificado renderizando.
- **Y es irreversible:** el RIP pasa el **DeviceCMYK a plancha tal cual**, sin corregirlo. En cambio
  el **DeviceRGB lo convierte él**, con el perfil del **material** — y en vinilo (látex/eco-solvente)
  ese gamut es más ancho que SWOP, así que reproduce mejor el verde, que está fuera del gamut CMYK.
- **Bonus de coherencia:** así el pliego especifica **el mismo color que los SVG del `kit.zip`**; la
  misma pieza impresa desde el ZIP y desde el pliego sale igual.
- **Reversible si la imprenta lo exige:** es una sola función (`setFill`/`setStroke` en `pdf.go`).

### PDF/X-1a: NO se declara, y por qué
Se pidió PDF/X-1a y **no se puede cumplir de verdad** hoy: exige PDF 1.3 (**sin capas**, y la capa de
corte era requisito), un **perfil ICC incrustado** y las **tipografías incrustadas**. Las tres
implican meter archivos licenciados al repo. Antes que declarar una conformidad que un preflight
tumbaría, el archivo **no la declara** y entrega lo que es la sustancia del pedido: **vectorial 1:1**,
`TrimBox`/`BleedBox`, sin rasterizados (no hay DPI que se quede corto), capa de corte y `Trapped`.
**Pendiente si una imprenta lo pide en firme:** incrustar un perfil CMYK + las fuentes en curvas.

### Sin dependencias nuevas: el PDF se escribe a mano
Las piezas son **geometría vectorial pura** (rectángulos, círculos, arcos, texto), así que
`internal/kit/pdf.go` escribe el PDF directamente. Sale más barato que arrastrar una librería y da
control sobre las dos cosas que la imprenta necesita y ninguna librería de Go expone bien: **capas**
(contenido opcional) y un **color plano con nombre** para el corte. Detalles que importan:
- El **kiss-cut va en un plano llamado `KissCut`** (magenta como alternativo), no en magenta de
  cuatricromía: el plóter busca una **separación con nombre**; un magenta de proceso se imprimiría
  como tinta encima del arte.
- Se dibuja en **milímetros y con la y hacia abajo**, igual que los SVG del kit, para que el mismo
  razonamiento de maquetación sirva en los dos sitios.
- **Anchos de Helvetica-Bold a mano** (métricas AFM): sin ellos no se puede centrar un texto ni
  comprobar que una línea cabe, y una línea que se sale **no se nota hasta que el vinilo ya está
  impreso**. `fitSize` baja el cuerpo antes que desbordar el arte.
- **Reproducible byte a byte** (sin fecha de creación): permite comparar lo que se mandó a imprimir
  con lo que genera el servidor hoy.
- El flujo va **sin comprimir**: son ~24 KB y así el archivo se audita en un editor de texto.

### Verificado sobre el PDF, no sobre el generador
Las pruebas **parsean el PDF ya escrito**: miden las guías de corte contra el borde de cada pieza
(tolerancia 0,01 mm), comprueban las 6 medidas exactas y que ninguna pareja quede a menos de 3 mm, y
**rasterizan el QR desde los operadores del propio flujo** para decodificarlo con `gozxing` y exigir
la URL de la máquina + ECC `H` — igual que ADR-026 hace con el PNG. Comprobado con mutaciones: si una
pieza cambia de medida, si una guía se desplaza 1 mm o si la marca tapa más QR del debido, fallan.

### Dos diferencias a propósito con las piezas del `kit.zip`
- **La placa del pliego VA CON FONDO** oscuro, al contrario que `placa.svg` (pensada para vinilo
  transparente): en el pliego **todas las piezas comparten material**, y sobre vinilo blanco sin
  imprimir el texto claro no se vería.
- **La placa dice `GRABI M001`, sin el punto** del logotipo: aquí "GRABI" es **texto identificador**
  junto al id, no el wordmark. El wordmark con punto verde es la **pieza 4** (cabecera).

### Addendum (2026-08-14) — la cabecera y el QR se achican para caber en la máquina real
- **Origen:** al cuadrar el mockup 3D con la **carcasa ya cortada** (38 × 46 × 68 cm, seis láminas:
  68×46 ×2 · 38×46 ×2 · 38×68 ×2) salió que la franja de cabecera del frente mide **92,5 mm**, y ahí
  **un QR de 100 mm no cabe**. La madera ya estaba en corte; los stickers, no.
- **Pieza 4 (cabecera): 280×70 → 240×60 mm.** **Pieza 6 (QR): 100×100 → 80×80 mm.** El símbolo queda
  en ~49 mm de lado, muy por encima del mínimo imprimible de 35 mm, y **sigue decodificando** (la
  prueba lo rasteriza del PDF y lo lee con `gozxing`).
- **El pliego baja de 320 a 310 mm de alto.** Las alturas suman 290 (180 + 60 + 50) y con margen y
  separaciones dan 306, que aún no entra en los 300 del mínimo de imprenta.
- **Bug que cazó la prueba de retícula:** la X del QR se calculaba como *margen + ancho de la
  cabecera + separación*. Al estrechar la cabecera a 240, el QR se corrió a la izquierda y **se montó
  sobre la placa** (que sigue midiendo 250 de ancho). Ahora se mide contra la pieza **más ancha** de
  la columna apilada. Es el valor de tener la retícula verificada: el solape era de 7 mm y en pantalla
  no se ve.
- **Cabecera y QR pasan a dimensionarse por proporción** dentro de su pieza (cuerpo del wordmark,
  lado del QR, rótulo), no con milímetros fijos: la pieza ya cambió de tamaño una vez.
- **En el mockup los dos stickers van a su medida real**, no estirados para llenar la franja. Antes se
  derivaban del alto disponible, así que cualquier cambio en la caja los redimensionaba y el modelo
  dejaba de mostrar lo que se manda a imprimir.
- **De paso, el modelo 3D no era fiel a las láminas cortadas:** el frente estaba dibujado 38 × **44**
  (perdía 0,6 abajo, holgura de cuando giraba como puerta, y 1,4 arriba, porque moría bajo el techo en
  vez de tapar su canto) y el piso 35,2 × 65,2 en vez de 38 × 68. Corregidos: las seis caras coinciden
  ya con la lista de corte. **Ojo para el ensamble:** las seis medidas describen cada cara como la
  exterior completa, lo que con espesor real no encaja a tope — alguna lámina tiene que ir por dentro
  o el exterior crecerá el espesor en dos direcciones. El modelo asume que **38 × 46 × 68 es el
  exterior acabado** y que el frente tapa los cantos.

### Addendum (2026-08-13) — el wrap derecho copia la composición de `instrucciones.svg`
- **Origen:** Daniel pasó como referencia el panel de `instrucciones.svg` y pidió que **el sticker de
  "sin efectivo" se vea así**. Cambia solo la pieza 2; el resto del pliego queda igual.
- **Copy:** deja de ser una línea con separadores (`"Sin efectivo · sin datáfono · solo tu celular"`)
  y pasa a las **tres líneas con punto** de `instrucciones.svg` — **"Sin efectivo." / "Sin datáfono."
  / "Solo tu celular."** — con la tercera en verde. Es el copy canónico del addendum de ADR-026.
- **Composición: la pieza 2 es la RÉPLICA COMPLETA del panel**, no solo su bloque de texto. Lleva
  **barra verde vertical de borde a borde** en el canto izquierdo (6 mm, la misma proporción que los
  4 mm sobre 300 de `instrucciones.svg`) **en vez de** los filetes horizontales; el **dominio en
  mono** bajo el argumento de venta; el **filete divisor** vertical; y a la derecha los **tres pasos
  numerados** en círculos verdes, partidos en dos líneas como en el panel. La **marca fantasma** va
  abajo a la derecha, **detrás del paso 3** (se pinta antes) y entera dentro del arte.
- **Los tres pasos quedan en DOS piezas del pliego:** la 2 (wrap derecho) y la 3 (panel vertical de
  8 × 18 cm). Es deliberado —Daniel pidió las dos— y no es un descuido: son sitios distintos de la
  máquina y el que compra solo mira uno. Si algún día sobra, se cae la pieza 3, que es la pequeña.
- **El copy vive en dos sitios** — las constantes `CopySinEfectivo` y `PasosInstrucciones` (que
  componen el pliego pieza a pieza) y literales dentro de la plantilla de `instrucciones.svg`. Que no
  se separen sin que nadie se entere lo vigila `TestElCopyDelWrapDerechoEsElDeInstruccionesSVG`, que
  renderiza el SVG real y exige encontrar las nueve líneas.
- **La pieza 3 (panel vertical de 3 pasos) se rehace CENTRADA**, con otra referencia de Daniel. Deja
  de ir alineada a la izquierda con el título en verde: ahora la jerarquía la hace el **contraste**
  —número en círculo verde, **título grande y claro**, **detalle en mono pequeño y atenuado**— y un
  **filete corto centrado** separa cada paso del siguiente. El **último no lleva filete**: cerraría
  el panel por abajo y se leería como que falta un cuarto paso. Se maqueta **en flujo** (cada
  elemento empuja al siguiente) y no con retícula fija, porque el paso 2 lleva una línea de detalle
  más que los otros: con posiciones fijas o queda descuadrado o hay que darle a los tres el hueco del
  más alto. El detalle del paso 2 se parte **"con Bre-B / desde tu banco"**, no por donde desborda.
- **Toda la mono del pliego pasa a Courier-Bold, y el detalle de los pasos de `--muted` a `--fg`**
  (Daniel, viendo el impreso: *"el blanco está muy oscuro y la letra delgada"*). Tiene razón y la
  razón es física, no de gusto: `--muted` (#8FA79A) es texto **atenuado de pantalla**, y a 5,4 mm de
  cuerpo con un trazo tan fino como el de Courier, sobre fondo casi negro y en vinilo, se apaga. Con
  `--fg` el contraste sube de ~7:1 a ~16:1. **La redonda ya no se declara** en el PDF: el archivo
  solo lleva las dos fuentes que usa.
- **Sigue en `--muted` el dominio del wrap derecho** (`grabi.napi.lat`): ahí es deliberadamente
  secundario, va a 9 mm de cuerpo —el triple— y así está también en `instrucciones.svg`. Si al ver
  el impreso se pierde, se sube igual.
- **Fuera la previsualización de la placa** del bloque "Kit físico" del panel (Daniel). Deja
  desactualizado ese punto de **ADR-026**, que decía "previsualización del QR y de la placa": ahora
  solo se previsualiza el **QR**, y las piezas se descargan. De paso el detalle de máquina deja de
  renderizar el SVG de la placa en cada carga. Una prueba comprueba que **no vuelva a colarse**.
- **Los números de objeto del PDF pasan a escribirse con `ref()`** en vez de a pelo. Al meter la
  fuente nueva hubo que renumerar una decena de enlaces entre objetos, y basta con olvidar uno para
  que el PDF se abra roto sin que ninguna prueba lo note.
- **Fuera la línea de identificación del margen inferior** (decisión de Daniel). Iba en el respaldo
  que se tira y no ensuciaba ningún sticker, pero el pliego se quiere limpio: **todo lo que se
  imprime es sticker**. Consecuencia a tener presente: el archivo ya **no lleva encima** el "1:1, no
  reescalar", ni el aviso de la capa de corte, ni el del RGB y las tipografías. **Esas cuatro cosas
  hay que decírselas a la imprenta por fuera** (§8.1 las lista). Si algún día molesta repetirlo, lo
  natural es un `LEEME` junto al PDF, no volver a escribir sobre el pliego.
- **Queda una asimetría en el par de wraps**, a la vista y consciente: el **izquierdo** conserva los
  filetes horizontales del banner y el **derecho** ahora lleva barra vertical. Van uno al lado del
  otro en la máquina. **Pendiente de decisión de Daniel:** unificar los dos (barra vertical en ambos)
  o dejarlo como está a propósito.

### Alcance dejado fuera (anotado, no hecho)
- El PDF **no entra en el `kit.zip`**: son dos formas de pedir lo mismo (editar piezas vs. mandar a
  imprimir) y meterlo obligaría a reabrir `ZipFiles` y su `LEEME.txt`. Trivial de añadir si conviene.
- **No hay previsualización del pliego** en el panel, solo el botón de descarga.

## ADR-026 · Kit físico por máquina: QR con la marca encima (ECC H) + calcomanías, generados al vuelo
- **Fecha:** 2026-08-11 · **Autor:** Agente de Software (02) + Daniel.
- **Decisión:** el panel genera el **material físico de cada máquina** desde el **detalle de la
  máquina** (`/admin/m/{id}`), **no** como sección aparte: bloque "Kit físico" con "Descargar QR",
  "Descargar kit de stickers (.zip)" y previsualización del QR y de la placa. **Cierra el pendiente
  de ADR-025** ("el QR de la máquina se hace a mano"). Es **capa nueva de admin**: no toca el
  contrato del token, la conciliación, `/m/{id}` ni `/scan`.
- **Endpoints** (`internal/kit` + `internal/web/kit.go`), todos con sesión de admin:
  `GET /admin/machines/{id}/qr.svg`, `.../qr.png` (ambos con `?size=`, acotado a 128–2048) y
  `.../kit.zip` (qr.svg · qr.png 1024 px · sticker-frente.svg · placa.svg · wrap-lateral.svg · LEEME.txt).
- **El QR codifica la URL pública `https://grabi.napi.lat/m/{id}`**, no un token: es el mismo texto
  que valida `/scan` (ADR-025), así que el escáner propio y la app de cámara llevan al mismo sitio.
- **ECC nivel H + logo ≤ 20% del área.** El símbolo se genera con corrección **H** (~30% de
  redundancia) *porque* encima va la marca compacta (visor + punto, identidad-visual-v1 §3) sobre un
  **cuadro blanco opaco**. El cuadro mide **0,40 del lado del símbolo ⇒ ~16% de su área** (~10% del
  área total con la zona de silencio), y se fuerza a un número **impar de módulos** para que quede
  centrado sin partir ninguno por la mitad (un módulo a medias despista al lector más que uno tapado).
- **Verificado decodificando, no mirando:** las pruebas **escanean el PNG generado** con `gozxing`
  (decodificador independiente del generador) y exigen que devuelva la URL original **y** que el
  símbolo reporte ECC `H`, para tres ids y tres tamaños. Nueva dependencia **solo de pruebas**.
- **401, no 303, en los archivos.** El resto del panel redirige al login; estos endpoints devuelven
  **401**: quien pide un `.svg`/`.png`/`.zip` recibiría el HTML del login disfrazado de imagen.
- **Nada se persiste en disco.** Todo se arma en memoria en cada petición desde plantillas Go +
  `skip2/go-qrcode`. No hay archivos que invalidar si cambia la marca ni basura que respaldar.
- **Piezas en milímetros** (SVG a tamaño real para imprenta; PNG para digital) — arte definido por el
  mockup de Daniel, ver addendum. Las tipografías se declaran con sustituto (`Archivo, Arial Black`),
  y el `LEEME.txt` le pide a la imprenta pasarlas a curvas, imprimir al 100% y **no recortar la zona
  de silencio**.
- **La placa dice `GRABI {ID} · {nombre de la máquina}`:** el modelo **no tiene columna de ciudad**;
  hoy el "nombre" del panel es el punto/ubicación. Si se quiere una ciudad propia, entra en el
  **panel de Configuración** pendiente de ADR-022, no aquí.
- **Pendiente (no bloquea):** el detalle de máquina ya tenía **desbordamiento horizontal a 390 px**
  (los botones de la cabecera); medido `scrollWidth=477` **con y sin** el bloque nuevo — es previo y
  queda anotado para arreglarlo aparte.

### Addendum (2026-08-11) — arte de las calcomanías según el mockup, y el banner NO lleva QR
- **Origen:** Daniel pasó el mockup (render 3D de la máquina) con el lenguaje visual definitivo. Se
  **mantienen las tres piezas** (`sticker-frente` · `placa` · `wrap-lateral`): no se añaden `pasos.svg`
  ni `cabecera.svg`. Cambia **solo el arte**.
- **Lenguaje (aplicado a las tres):** composición **apaisada y alineada a la izquierda**; **filetes
  verdes** arriba y abajo; **tagline en tres líneas** con las dos primeras en `--fg` y **"agárralo." en
  verde**; la marca compacta dentro de un **cuadro verde** con la tinta oscura (nunca clara sobre el
  verde, identidad-visual-v1 §4); **marca fantasma** gigante de fondo (`#151E19`, apenas más clara que
  el panel: más contraste compite con el titular, menos desaparece al imprimir); bajada mono
  **"Sin efectivo · sin datáfono · pago Bre-B"**.
- **El banner del frente NO lleva QR** (decisión de Daniel). El QR se pega **aparte**, desde `qr.svg`,
  **a la altura de la mano**, donde el celular lo encuadra sin agacharse. Ventaja operativa: el banner
  es **idéntico para todas las máquinas** (se manda a imprimir en lote) y lo único personalizado por
  máquina es el QR y la placa. Tamaño: **400×185 mm**.
- **La placa va SIN FONDO** (90×30 mm), como en el mockup: vinilo transparente o impresa directa sobre
  el cuerpo. Dice **`GRABI. · {ID}`** — el mockup **quita la ciudad**: quien está frente a la máquina
  ya sabe dónde está, y el dato que importa para soporte es el id. El nombre del punto sigue en el
  encabezado del `LEEME.txt`.
- **`wrap-lateral.svg` se ELIMINA y en su lugar entra `instrucciones.svg`** (300×160 mm, mockup de
  Daniel): a la izquierda el argumento de venta (**"Sin efectivo. / Sin datáfono. / Solo tu celular."**,
  la última línea en verde) más el dominio en mono; a la derecha los **tres pasos numerados** en
  círculos verdes ("Escanea el QR de la máquina" · "Paga con Bre-B desde tu banco" · "Muestra el QR y
  agárralo"), separados por un filete vertical. **Barra verde de borde a borde** en el canto izquierdo
  (dentro del `clipPath` del panel, para que las esquinas se las redondee la propia pieza) y **marca
  fantasma ENTERA** en el hueco libre bajo el paso 3. Las dos cosas se corrigieron tras verlo impreso:
  con márgenes la barra se lee como un canto suelto, y la marca recortada por el borde parece un error
  de montaje, no una marca de agua. Ambas quedan fijadas por pruebas.
- **Por qué reemplaza a la tira del costado:** el costado no lo mira nadie; **quien nunca ha comprado
  en una GRABI necesita saber qué hacer**, y eso se lee de frente, al lado del QR. El cuerpo del paso
  va en **Space Grotesk 700**, no en mono (la mono cansa en frases, landing-v2 §7).
- **El panel de instrucciones no menciona ninguna máquina** (dice `grabi.napi.lat`, no `/m/{id}`): es
  idéntico para todas, igual que el banner. Hay una prueba que lo fija.
- **El tagline se parte por palabras, nunca se reescribe.** Hay una prueba que reconstruye las tres
  líneas y exige que den exactamente `Tagline` (identidad-visual-v1 §1); si algún día deja de tener
  tres palabras, cae entero en la primera línea en vez de romperse.
- **Verificado (2026-08-11):** las tres piezas renderizadas en navegador **sin las tipografías de marca
  instaladas** (el peor caso de la imprenta, sustituto más ancho): ninguna línea se sale del arte.

---

## ADR-025 · Escáner propio del QR de la máquina (`GET /scan`) con destino validado
- **Fecha:** 2026-08-11 · **Autor:** Agente de Software (02) + Daniel.
- **Decisión:** GRABI tiene su **propia página de escaneo**, `GET /scan`: abre la cámara del celular,
  lee el QR pegado en la máquina y lleva al cliente a `/m/{id}`. Server-rendered + JS vanilla
  (ADR-011bis), con el sistema de diseño de `base.html` (ADR-022). Es **capa nueva**: no toca el
  contrato del token, la conciliación ni `/m/{id}`.
- **Por qué:** el cliente que no escanea con la app de cámara (o cuyo QR está rayado) se quedaba sin
  camino. El caso reportado es el peor: quien teclea `grabi.napi.lat/M001` **sin `/m/`** caía en un
  404 cuyo único botón era "volver a inicio", que no resuelve nada.
- **Integración con los errores:** en `notfound.html` y `machine_notfound.html` el CTA principal pasa
  a ser **"Volver a escanear" → `/scan`**, y "Ir al inicio" → `/` queda como secundario. Se elimina
  el `history.back()` de `machine_notfound` (volvía a la app de cámara, no a un escáner).
  `machine_expirada`/`machine_revision` **no cambian**: ahí la máquina se conoce y el reintento
  correcto es volver a esa tienda, no re-escanear.
- **jsQR 1.4.0 AUTOHOSPEDADO, no CDN** (`internal/web/static/vendor/`, embebido en el binario).
  Esta es la página que decide **a dónde navega** el cliente: un `<script>` de un tercero ahí es
  ejecución remota de código en el peor sitio posible, y además el celular puede estar en una red
  que bloquee el CDN. Coste: ~257 KB en el binario (~65 KB por la red, Caddy hace `encode gzip`) y
  actualizar a mano. Procedencia + hash verificable en `static/vendor/README.md`.
- **Regla de seguridad del destino (lo importante).** El QR es texto que cualquiera puede imprimir y
  **pegar encima** del nuestro. La página **NUNCA navega al URL que trae el QR**: exige un URL
  `http(s)` del **mismo host**, ruta `/m/{id}` e `id` que case `^M\d{3,}$`, y entonces **construye
  ella misma** la ruta relativa `/m/{ID}`. Cualquier otra cosa → "ese QR no es de una máquina GRABI"
  y sigue escaneando. Cierra phishing por QR pegado, `javascript:`/`data:`, sufijos de dominio
  (`grabi.napi.lat.evil.example`), otro puerto y `..` codificado.
- **La regex vive en UN solo sitio** (`machineIDPattern` en `scan.go`) y el handler la **inyecta en
  la plantilla** para el JS. Así el escáner del navegador y el servidor no pueden validar distinto,
  y las pruebas en Go cubren la regla de verdad.
- **El fallback manual funciona SIN JavaScript:** el formulario "Escribir el ID manualmente" es un
  `GET /scan?m=M001` real que el servidor valida con la misma regex y redirige (303). Un `m`
  inválido re-pinta el formulario con el error y **nunca** redirige (no hay redirect abierto: el
  destino se arma con un id ya validado, sin barras ni esquema).
- **Auto-off de la cámara:** se sueltan los tracks al redirigir, al ocultarse la pestaña y en
  `pagehide`. Se retoma sola al volver, solo si el permiso estaba concedido.
- **Verificado (2026-08-11):** QR reales generados con `internal/qr` decodificados por el jsQR
  vendorizado → `/m/M001` y `/m/M0042`; `https://evil.example/m/M001` y `https://grabi.napi.lat/admin`
  se leen pero **se rechazan**. 21 casos de la función de validación tal como se sirve al navegador,
  más las pruebas Go de `/scan` (`internal/web/scan_test.go`). Render revisado a 390 px sin scroll
  horizontal en los tres estados (escaneando / sin cámara / ID inválido).
### Addendum (2026-08-11) — el escaneo va limitado a ~9/s y se pausa al escribir el ID
- **Síntoma (Daniel, tras el merge):** en el celular, escribir el ID a mano iba lento y "la página
  parecía que pesara".
- **Causa medida:** el bucle decodificaba con jsQR en **cada frame de `requestAnimationFrame`**
  (~60/s). Coste por decodificación **en PC**: 11–17 ms con una escena normal (pared, frente de la
  máquina, QR encuadrado) y **hasta 450 ms** con un frame movido o con grano. El presupuesto de un
  frame a 60 fps son 16,7 ms: **una sola decodificación ya se lo comía entero**, y en un celular es
  varias veces peor → el hilo principal nunca quedaba libre para el teclado ni el repintado.
  Peor aún, **nada pausaba el bucle** al abrir "Escribir el ID manualmente": la carga máxima caía
  justo mientras el usuario tecleaba.
- **Descartado como causa (también medido):** la red (15,6 KB de HTML + 60 KB de jsQR ya
  comprimidos por Caddy) y el canvas (`drawImage` + `getImageData` ≈ **1 ms**/frame, irrelevante).
  El parse de los 257 KB de jsQR sí pesa, pero **una sola vez** al abrir, no al escribir.
- **Decisión:** (1) **tope de ~9 decodificaciones por segundo** (`SCAN_MS=110`) — nadie apunta un QR
  menos de un segundo, así que 9 oportunidades/s sobran; y (2) **pausar la decodificación mientras
  el bloque manual está abierto** (evento `toggle` del `<details>`), que es exactamente cuando el
  usuario teclea. El bucle sigue atado a `rAF` (así se sigue deteniendo solo con la pestaña oculta):
  los frames que no tocan son una comparación de tiempos y nada más. La **cámara no se apaga** al
  abrir el bloque manual, solo se deja de decodificar, para que al cerrarlo se reanude al instante.
- **Verificado:** ejecutando el script **tal como se sirve** contra un DOM simulado con reloj
  virtual: **60,3/s → 8,7/s** escaneando, y **60/s → 0/s** con el bloque manual abierto, reanudando
  a 8,7/s al cerrarlo. Guardado como regresión en `scan_test.go`.
- **No se tocó** la resolución de decodificación (640 px) ni la animación del punto verde. Medido:
  a 384 px el QR **sigue decodificando** y el coste baja de 16,6 a 6,3 ms; y el `box-shadow` animado
  repinta de más. Quedan como mejoras disponibles si hiciera falta más margen.

- **Pendiente (no bloquea):** ~~generar desde el panel la **calcomanía imprimible** del QR por máquina~~
  → **HECHO en ADR-026**; y decidir si `/{ID}` sin `/m/` debería redirigir en vez
  de dar 404 — por ahora da 404 **a propósito**, y el 404 ofrece volver a escanear.

---

## ADR-024 · Landing v2: la experiencia arriba, el negocio abajo (+ QR con contador y re-emisión)
- **Fecha:** 2026-07-26 · **Autor:** Agente de Software (02) + Daniel.
- **Decisión:** la landing se reordena en **dos discursos** (spec [`especificaciones/landing-v2.md`](./especificaciones/landing-v2.md),
  que **supera** a v1 en estructura, hero y campos del formulario):
  **hero + recorrido venden la experiencia de compra**; la **sección B2B vende el negocio**.
  Orden: hero → cómo funciona → puente → **para tu negocio** → por qué GRABI → contacto → piloto → footer.
- **Cómo funciona = 4 pasos + teléfono sticky.** Se **descartó** el carrusel/acordeón 3D con
  auto-rotación: pelea con la lectura, pesa en Android de gama media e ignora `prefers-reduced-motion`.
  La pantalla del teléfono cambia con el scroll (CSS, sin WebGL). El paso activo se calcula por
  **posición respecto a la línea de lectura** (42%
  del alto), no con bandas de `IntersectionObserver`: con bandas, el enlace del nav y el paso quedaban
  desfasados según el orden de las entradas.
- **Las pantallas del mockup son réplicas de las pantallas reales** (`machine_public`, `machine_pago`,
  `machine_qr`): mismo copy y mismos elementos, medidas en `em` sobre el tamaño del dispositivo. No son
  capturas PNG (no hay binarios en el repo y las fotos de producto viven en `data/uploads`, git-ignored):
  los thumbnails de la tienda son **ilustraciones SVG** hasta que existan fotos reales.
- **Inclinación 3D bajada a ~5°** (antes 17°) para que el texto interno siga legible, y **dos teléfonos
  como máximo** en el hero: tienda atenuada detrás, QR firmado delante. Por debajo de 1180px queda uno.
- **Addendum (2026-07-26): en móvil (<820px) no se pinta NINGUNA maqueta de teléfono.** Ni la del hero
  ni las capturas por paso (que existían solo para móvil y se eliminaron del HTML: −7 KB por respuesta
  para todos). Una maqueta de teléfono dentro de un teléfono no aporta, empujaba los CTAs fuera de la
  primera pantalla y costaba pintar blur + glow + transforms en gama media. El sticky ya no era visible
  en móvil, así que su sincronización por scroll también se apaga por debajo de 820px (sin rAF por
  frame). El recorrido se lee como texto; en escritorio no cambia nada.
- **Formulario B2B** (reemplaza correo+celular de v1 §3): **nombre · tipo de espacio · ciudad ·
  WhatsApp**, los cuatro obligatorios, con validación en vivo y select validado contra lista en el
  servidor. El **botón de WhatsApp** solo aparece si `GRABI_WHATSAPP` está definido: sin número
  configurado no se publica ningún contacto (misma regla de ADR-023).
- **Pantalla del QR (producción, no mockup):** "✓ Pago confirmado" pasa a ser el bloque principal;
  la expiración es un **contador regresivo** con la hora absoluta al lado; se listan los **ítems**
  comprados; hint de brillo junto al QR. Al vencer, el QR se atenúa y aparece **"Generar uno nuevo"**
  → `POST /m/{id}/orden/{jti}/reemitir`, que **re-firma conservando el `jti`** (sigue siendo de un
  solo uso, contrato §3) y solo renueva `exp`. `store.RefreshOrderToken` solo actúa sobre
  `paid`/`paid_sim`: nunca sobre pendientes (nadie pagó), dispensadas (el producto salió) ni canceladas.
  **El contrato del token no cambia.**
- **Accesibilidad:** el texto mono pequeño sube de `--faint` a `--muted` para cumplir AA.
- **Pendiente (sin cambios):** tabla `leads` + sección "Interesados" del admin. Hasta entonces el lead
  se registra en el **log del servidor**.

---

## ADR-023 · La landing pública es la home (`GET /`); el panel se queda en `/admin`
- **Fecha:** 2026-07-26 · **Autor:** Agente de Software (02) + Daniel.
- **Decisión:** `GET /` sirve la **landing pública de la marca** (spec [`especificaciones/landing-v1.md`](./especificaciones/landing-v1.md),
  mock `software/mockups/GRABI Landing.dc.html`). Antes la raíz **redirigía al login del admin**:
  cualquiera que entrara a `grabi.napi.lat` veía el panel. El panel sigue en `/admin` (sin cambios).
- **Razón:** la raíz es la cara pública de la marca y el destino natural del "volver a inicio" de los
  404. Exponer el login como home era confuso y regalaba superficie de ataque a quien no la busca.
- **Implementación:** plantilla `landing.html` + clases nuevas en `base.html` (mismo sistema de
  diseño "kiosko oscuro", ADR-022; **no** se introdujo un segundo stylesheet). Server-rendered con JS
  vanilla mínimo (ADR-011bis). La landing controla su propio layout (secciones a todo el ancho): se
  añadió el flag `page.Landing` para saltarse `.pubwrap`.
- **Formulario de interesados:** los inputs (correo* / celular* / nombre / mensaje), el **honeypot**,
  el **rate-limit por IP** (5 envíos / 10 min) y la validación viven ya en `POST /interesados`.
- **⚠️ Pendiente inmediato (siguiente commit):** la **tabla `leads`** (spec §5) y la sección
  **"Interesados"** del admin (§4). Hasta entonces el lead **no se persiste**: queda en el **log del
  servidor** (`docker compose logs app`) para no perderlo. Al crear la tabla, se reemplaza ese log por
  el insert — el resto del flujo ya está hecho.
- **Botón "Volver a inicio" → `/`** añadido en `notfound.html` y `machine_notfound.html` (§6), y como
  enlace secundario en `machine_expirada.html` y `machine_revision.html`.
- **Datos de contacto:** el footer va **sin correo/WhatsApp/Instagram** (los del mock eran de relleno);
  se publican cuando existan de verdad. El único canal de contacto es el formulario.

---

## ADR-022 · Rediseño completo de UI (kiosko oscuro 1a) + canales, reabastecimiento y panel de Configuración (pendiente)
- **Fecha:** 2026-07-25 · **Autor:** Agente de Software (02) + Daniel.
- **Decisión:** se rediseñó **todo** el front al lenguaje visual **"kiosko oscuro / neón" (dir 1a)**,
  fiel a los mockups, en móvil y escritorio. El sistema de diseño vive en
  `software/internal/web/templates/base.html` (paleta, tipografías Space Grotesk / IBM Plex Mono /
  Archivo por Google Fonts, componentes) + **menú lateral (sidebar)** en el admin.
- **Pantallas cubiertas (todas):**
  - **Cliente:** compra (lista en móvil / dos columnas con panel "Tu pedido" en escritorio),
    esperando pago (spinner + barra de tiempo real), QR, revisión, expirada, y **estados de error**
    (máquina no encontrada con el id + 404 genérico con catch-all de rutas).
  - **Admin:** login, dashboard (tarjetas de máquina), detalle de máquina (tarjetas por canal +
    modo **Reabastecer** + modal de producto con dropzone de foto + 4 modales de confirmación),
    órdenes (chips de filtro + tabla/tarjetas + **auto-refresh 20 s** conservando el filtro por URL),
    movimientos (abonos que NO casan).
- **Cambios de backend que trajo:**
  - **`machines.channels`** (migración idempotente `ALTER TABLE ... ADD COLUMN IF NOT EXISTS`, default 4)
    para dibujar los **canales LIBRES**; se elige al crear la máquina.
  - **`SetStock`** por canal → **reabastecimiento manual** (conteo físico real, ADR-012).
  - **`ListUnmatchedMovements`**: solo abonos sin casar (huérfano/fallido/descartado/conflicto).
  - **Sin motor = oculto de la venta:** el catálogo público y `buildItems` filtran los canales no
    cableados → **CIERRA el pendiente de ADR-017** ("hoy solo avisa, no oculta").
  - Token de depuración solo en dev; botón "simular pago" solo con `-allow-sim`.
- **Terminología (decidido):** la **UI dice "canal"**; el **código/token/DB/firmware siguen en `slot`**
  (interno; el contrato del token es sagrado). Mapean 1:1.
- **Fuentes:** hoy por Google Fonts (`<link>` + `display=swap`). **Optimización futura:** self-host de
  las fuentes por perf/privacidad (no bloquea el piloto).

### Pendiente a futuro → sección/panel de CONFIGURACIÓN por máquina (no bloquea el piloto)
Hoy varias cosas de la máquina no se pueden editar tras crearla o dependen del `.env`. Falta una
**sección de "Configuración"** en el panel admin que permita:
- **Editar la cantidad de canales** de una máquina (hoy solo se fija al crearla).
- **Configurar la llave Bre-B por máquina desde el panel** (hoy vive en la env `GRABI_BREB_KEY_M00X`,
  ADR-014): poder **setear/editar la llave al crear o editar la máquina**, guardándola en la DB, para
  **no depender del `.env`** ni de un redeploy, y tener una llave propia por cada máquina.
- Otros ajustes de máquina en el mismo lugar: **activar/desactivar** (fuera de servicio), nombre/ubicación, `kid`.
- **Nota de seguridad:** la llave Bre-B **no es secreta** (solo sirve para *recibir*), así que guardarla
  en la DB es aceptable. NO aplica a secretos reales (llave privada Ed25519, App Password IMAP): esos
  siguen fuera del repo, en env/secreto (CLAUDE.md §4).

## ADR-021 · Arranque robusto contra Postgres + servicio AWS (EC2 + Docker Compose) + secretos
- **Fecha:** 2026-07-22 · **Autor:** Agente de Software (02).
- **Contexto:** al migrar el desarrollo local a Postgres en Docker (rumbo a AWS, ADR-020), el
  servidor moría al primer arranque con volumen vacío: `web` no conectaba y salía con exit 1.

### Parte A — Arranque robusto (DECIDIDO, implementado)
- **Causa raíz:** en el **primer arranque** (volumen vacío), la imagen oficial de Postgres corre
  un servidor **temporal** que solo escucha en el **socket Unix**, no en TCP. El healthcheck
  `pg_isready -U grabi -d grabi` (por socket) marcaba el contenedor **Healthy** antes de tiempo →
  `web` arrancaba, intentaba conectar por **TCP** a `db:5432` → `connection refused` → `log.Fatalf`.
  Un segundo después Postgres abría el puerto TCP real, ya demasiado tarde. (Por eso un segundo
  `up`, con el volumen ya inicializado, funcionaba.)
- **Decisión (dos capas que se refuerzan):**
  1. **Reintento con backoff en `store.Open`** (`internal/store/store.go`): reintenta el `Ping`
     hasta ~30s (0.5s→3s) en vez de morir al primer fallo. Cubre el arranque local **y** el caso
     de producción: **RDS** puede estar transitoriamente inalcanzable (failover/reinicio) y así la
     app espera en lugar de entrar en crash-loop.
  2. **Healthcheck por TCP** en `docker-compose.yml`: `pg_isready -h 127.0.0.1 ...`. El `-h` fuerza
     TCP, así que el check NO pasa durante la fase de init (socket-only) y `service_healthy` por fin
     significa "el puerto TCP acepta conexiones". Cierra la carrera de raíz.
- **Verificado (2026-07-22):** `docker compose down -v` + `up --build` con volumen limpio → `web`
  arranca sin `connection refused` ni exit 1, esperando a que la DB abra TCP.

### Parte B — Servicio AWS: EC2 pequeña con Docker Compose (DECIDIDO 2026-07-22)
- **Contexto que forzó la decisión:** el código asumía **App Runner + RDS**, pero **AWS App Runner
  cerró a clientes nuevos el 30 de abril de 2026** (verificado en docs de AWS). Como GRABI aún no es
  cliente, App Runner queda **descartado**. AWS recomienda ECS Express Mode como sucesor.
- **Alternativas evaluadas (costo aprox./mes, us-east-1):**
  - **Lightsail Containers** ~$7 fijo (HTTPS + 500 GB incluidos) — lo más simple/managed para 1 servicio.
  - **ECS Fargate + ALB** ~$25–28 — el **ALB (~$16–19)** mata el costo con un solo servicio.
  - **ECS Express Mode** (recomendado por AWS) ~$27–29 — solo competitivo con **5+ servicios** (ALB compartido).
  - **EC2 pequeña (t3/t4g.micro) + Docker Compose** ~**$0 el 1er año** (free tier), luego ~$6–8.
- **Decisión (Daniel):** **EC2 pequeña corriendo el `docker-compose` que ya tenemos** (contenedor
  web + Postgres en la misma caja), por **control total** de todo el stack y **costo casi nulo** en
  el piloto (free tier). Encaja con ADR-020 (pay-on-demand; Daniel acepta más setup a cambio de menos costo).
- **Implicaciones vs. el plan "contenedor + RDS":**
  - **Postgres deja de ser RDS:** corre como contenedor en la misma EC2 (el `docker-compose` actual).
    **Backups los gestionamos nosotros** (`pg_dump` por cron → S3, trivial y barato). Migrar a RDS
    queda como opción de crecimiento cuando el piloto valide.
  - **Uploads de fotos persisten** en un **volumen/bind-mount** de la EC2 (ya NO son efímeros como en
    App Runner) → se **elimina la urgencia de mover fotos a S3**; S3 pasa a "opcional al escalar".
  - **TLS/HTTPS:** lo pone un reverse-proxy en la misma caja (Caddy/nginx con Let's Encrypt) para
    `grabi.napi.lat`, o Cloudflare delante. (Antes lo daba App Runner.)
- **Ruta de crecimiento:** cuando haya varias máquinas → **ECS Fargate + RDS** (ahí el ALB ya se
  justifica y se gana autoescalado + DB managed).

### Parte C — Estrategia de secretos (deploy-time vs runtime)
- **Principio:** cada secreto vive donde se **usa**. Dos momentos distintos:
  - **Deploy-time (GitHub Actions secrets):** solo lo que el pipeline necesita para desplegar. Ideal
    **OIDC** (rol IAM temporal) en vez de claves AWS de larga vida; a lo sumo `AWS_ACCOUNT_ID`/región,
    host/usuario SSH de la EC2.
  - **Runtime (en la EC2):** `DATABASE_URL`, `ADMIN_PASS`, `DSP_PRIVATE_KEY`, IMAP (`GRABI_IMAP_*`),
    llaves Bre-B (`GRABI_BREB_KEY_M00X`) → **NO** en GitHub ni horneados en la imagen; viven en un
    **`.env` git-ignored en la EC2** (permisos `600`), que el `docker-compose` inyecta como env al
    contenedor. Respeta CLAUDE.md §4 (la llave privada Ed25519 nunca en repo/imagen).
- **Opción de endurecer (no urgente):** si se quiere sacar los secretos del disco de la EC2, usar
  **SSM Parameter Store (SecureString)** — **gratis** en tier estándar — y cargarlos al arranque.
  Para el piloto el `.env` en la caja (con permisos estrictos) es suficiente.

### Addendum (2026-07-25 · Daniel) — dos puntos operativos cerrados
- **Build en la EC2 sostenido por swap:** el `docker compose ... up -d --build` compila la imagen en
  la propia t3.micro (1 GB RAM). Para evitar OOM durante el build se dejó **swap de 2 GB activo** en la
  caja. Con eso el build en la instancia es viable y NO se mueve a build-en-Actions/registry por ahora.
- **Backups → diferidos para el MVP:** con **una sola máquina** y datos recreables (catálogo/órdenes),
  el respaldo `pg_dump`→S3 (y el de la carpeta de uploads) **no es necesario todavía**. Se retoma antes
  de escalar o si el piloto empieza a acumular datos con valor. No es asesoría de continuidad; es una
  decisión de alcance de piloto.

## ADR-020 · Despliegue en AWS (pay-on-demand) + CI/CD con GitHub Actions
- **Fecha:** 2026-07-22 · **Autor:** Daniel.
- **Decisión:** desplegar la web/servidor de GRABI en **AWS**, vinculando el servidor directamente
  (no un VPS gestionado). Modelo **pay-on-demand** para **minimizar costo** en fase piloto.
- **Razón (costos):** los VPS de precio fijo salen más caros para 1 máquina con tráfico bajo:
  **Hostinger ≈ $70.000/mes**, **HostGator ≈ $35.000/mes**. AWS por demanda permite pagar solo por
  lo que se consume (posible free tier / instancia mínima), aunque implique **más complejidad técnica**.
  Daniel acepta ese trade-off (más setup a cambio de costo variable y escalabilidad).
- **CI/CD:** **integración y despliegue continuos con GitHub Actions → AWS**. Al hacer push a `main`
  (o al taggear release), el pipeline construye el binario Go y despliega automáticamente en AWS.
- **Alternativas descartadas:** VPS de precio fijo (Hostinger, HostGator) por costo fijo mensual
  mayor; despliegue manual (sin CI/CD) por fragilidad y esfuerzo repetido.
- **Pendiente (mañana 2026-07-23):** elegir el servicio AWS concreto (EC2 mínima vs. contenedor/Lightsail
  vs. serverless), configurar el pipeline de GitHub Actions, secretos (`.env` fuera del repo → AWS
  Secrets Manager / SSM), dominio `grabi.napi.lat` apuntando a AWS, y verificar el free tier / costo real.
- **Nota de seguridad:** la **llave privada Ed25519** y los secretos (`.env`, App Password, llave Bre-B)
  **nunca** al repo ni a la imagen; se inyectan vía gestor de secretos de AWS (mantiene la regla del token).

## ADR-019 · Alcance del piloto (máquina física, dominio, diferidos)
- **Fecha:** 2026-07-16 · **Autor:** Daniel.
- **Construcción física:** la hace un amigo mecatrónico (estudiante avanzado). La **electrónica ya se le entregó armada** (ESP32 + GM65 + sensor E18 + circuito de 4 motores + fuente 12V), así que no necesita specs de conexión. Las **ubicaciones** (lector, boca de salida, etc.) se definen luego con **prototipos virtuales**; no es prioridad ahora.
- **Canales / slots del piloto:** **4** (hay 4 motores). Elegir 4 productos "ganadores" (mezcla snack + bebida).
- **Mecanismo de dispensado:** **espiral tradicional** — un motor gira un resorte/espiral que empuja el producto de ese carril hasta la bandeja de salida. (Cierra el pendiente "espiral vs. gravedad".)
- **Refrigeración:** **NO** en el piloto → bebidas estables a temperatura ambiente (gaseosa, agua, jugo UHT, energizante). Menor costo/consumo/complejidad.
- **Dominio de la web:** **`grabi.napi.lat`** (gratis, subdominio de `napi.lat` que Daniel ya posee). Cierra ADR-016; `grabi.lat`/`grabi.com.co` quedan para cuando se escale.
- **Agregador Bre-B:** **diferido**. Para el MVP la **conciliación por correo** es suficiente; no se necesita agregador con API/webhook todavía.
- **Legal / trámites:** **diferidos** para el piloto de **1 máquina** (RUT/DIAN/facturación/sanidad). Bajo riesgo para validar unas semanas. **No eliminado:** formalizar **antes de escalar** o si el piloto opera de forma prolongada / con volumen. (Nota: no es asesoría legal; validar con profesional al formalizar.)

## ADR-018 · Conciliación: matching por monto exacto + nombre del pagador (en vez de monto único)
- **Fecha:** 2026-07-16
- **Decisión:** El cliente paga el **monto exacto (redondo)** y la conciliación desambigua con el **nombre de quien transfiere**. Match = **máquina + monto exacto + ventana de tiempo + nombre**. Se retira el "monto único" como mecanismo primario (mala UX: no dejaba pagar redondo); queda como **fallback configurable**.
- **Razón:** mejor experiencia (pagar el valor exacto) usando un dato que **ya viene en el correo** (nombre del pagador).
- **Reglas de seguridad (obligatorias):**
  1. **Campo "nombre de quien paga"** obligatorio en el formulario de compra (nombre de quien hará la transferencia, que puede no ser el comprador).
  2. **Matching de nombre por tokens tolerante:** normalizar (minúsculas, sin tildes, espacios colapsados); exigir que **todos** los tokens escritos por el cliente estén contenidos en el nombre del pagador del correo (subconjunto). Ignorar tokens < 3 caracteres.
  3. Candidatas = órdenes pendientes con misma máquina + **monto exacto** + dentro de la ventana + nombre-subconjunto.
  4. **1 candidata** → concilia y emite QR. **0** → sigue esperando. **≥2 (ambiguo)** → **NO dispensar**; marcar para revisión/soporte.
  5. **Idempotencia:** cada movimiento bancario se concilia una sola vez (no casar dos órdenes con el mismo pago).
- **Privacidad:** el nombre escrito y el del pagador se guardan en la DB (PII mínima); no exponer públicamente.
- **No afecta** el contrato del token ni el firmware; es solo lógica de conciliación (Dept. 02/04) + un campo en el formulario. Actualizar `negocio/spec-conciliacion-correo.md` y `especificaciones/ui-web-v1.md` (la zona de pago ahora muestra monto exacto + campo nombre).
- **Estado Software (02) — 2026-07-16: HECHO.**
  - **Datos:** `orders.payer_name` (columna nueva, migración idempotente por `ALTER TABLE`) + estado `ambiguous`; `store.MarkOrdersAmbiguous`.
  - **Nombre:** `bankmail.PayerMatches` normaliza (minúsculas, sin tildes/ñ, espacios colapsados) y exige que **todos** los tokens del cliente de ≥3 caracteres estén **contenidos** en el nombre del pagador; nombre vacío nunca casa.
  - **Conciliación (`concil`):** candidatas por (máquina + monto exacto + ventana); en modo por nombre se filtran por `PayerMatches`; **1→paga y emite QR, 0→huérfano (las pendientes siguen esperando), ≥2→`ambiguous`** (marca las órdenes, NO dispensa, registra el pago como conflicto). Idempotencia por `Message-ID` intacta.
  - **Web:** `POST /m/{id}/pagar` exige `payer_name` y cobra el **monto redondo exacto** (sin desambiguador); la pantalla de pago muestra monto exacto + nombre + instrucciones; nueva pantalla `machine_revision.html` para `ambiguous`.
  - **Fallback:** `GRABI_MATCH_MODE=unique_amount` restaura el monto único (sin nombre, con desambiguador) en web y conciliación.
  - **Verificado:** `go build ./... && go test ./...` verde (tests nuevos: match por nombre, ambigüedad no dispensa, nombre que no casa → huérfano, fallback por monto único, `PayerMatches`); smoke test web de ambos modos (campo nombre obligatorio, monto exacto, pantalla de revisión). Contrato del token y firmware **sin cambios**.
  - **✅ VALIDADO CON PAGO REAL (2026-07-16, Daniel):** prueba end-to-end con Bre-B real (montos bajados a propósito para gastar poco). Orden creada a nombre de **Santiago** (hermano), monto exacto y dentro de ventana. (1) Pagó **Daniel** → el nombre del pagador NO es subconjunto del declarado → **0 candidatas → huérfano → NO dispensó** (correcto: no entrega a un nombre que no coincide). (2) Pagó **Santiago** → nombre casa → **1 candidata → conciliada + QR emitido**. La regla de seguridad por nombre funciona en producción real. **Nota operativa:** el abono de Daniel quedó como `orphan` en `bank_movements` (dinero recibido sin orden casada → soporte/reembolso en operación).

## ADR-017 · UI Web v1: presentación + CRUD admin (sin tocar contrato ni conciliación)
- **Fecha:** 2026-07-16 · **Autor:** Agente de Software (02). Implementa [`especificaciones/ui-web-v1.md`](./especificaciones/ui-web-v1.md).
- **Alcance:** capa de **presentación + CRUD**. **NO** cambia el contrato del token ni la conciliación (ADR-015): el flujo orden→pago→QR y `SignOrder`/`MarkOrderPaid` quedan intactos. Server-rendered Go templates + JS vanilla, sin SPA (ADR-011bis).
- **Página pública `/m/{id}`:** cuadrícula tipo máquina (grid responsive: 2 col. móvil → 3–4 en pantalla grande), celdas ordenadas por slot con foto/placeholder, nombre, chip de slot, stock, precio y control **"– N +"** (JS vanilla, respeta stock, no baja de 0). Carrito con total en **barra inferior fija** móvil; botón Pagar deshabilitado sin ítems. El form sigue enviando `qty_<slot>` a `POST /pagar` (handler sin cambios).
- **Zona de pago:** llave Bre-B en **caja verde destacada** (nueva var `--accent-soft`/`--accent-2`) + botón **Copiar** (Clipboard API con fallback `execCommand` y feedback "¡Copiado!"), monto único también copiable, y 3 pasos numerados. Se mantiene el auto-refresh (`<meta refresh>`) que espera el QR.
- **Login del admin (reemplaza Basic Auth):** página propia `/admin/login` + **sesión por cookie** (`grabi_session`, HttpOnly, SameSite=Lax, Secure bajo TLS) con store **en memoria** (proceso único del piloto; TTL 12 h). Credenciales por **variable de entorno** `ADMIN_USER`/`ADMIN_PASS` (nunca en el repo, CLAUDE.md §4). Logout en `POST /admin/logout`.
- **CRUD de productos por máquina:** crear/editar/eliminar con **subida de imagen**. Decisiones de datos (solo columnas nuevas, migración idempotente por `ALTER TABLE`, sin tocar el modelo de conciliación):
  - `products += description, image_path`; `machine_products += wired` (motor conectado).
  - Fotos en carpeta de datos **`software/data/uploads/`** servida en `/uploads/` y **git-ignored** (no ensucia el repo). Validación por tipo real (`DetectContentType`) y tamaño (≤5 MB); nombre aleatorio.
  - Un "producto" del panel = producto global + su asignación de slot; al **mover de slot** se asigna el nuevo **antes** de liberar el viejo (si no, el GC de productos huérfanos dispara un fallo de FK). Eliminar un slot borra el producto global solo si queda sin referencias.
- **Avisos al admin (ui-web-v1 §4):** modal reutilizable en `base.html`. ⚠️ (canal físico al asignar/mover slot, slot **sin motor**, eliminar con **stock > 0**) exigen confirmación explícita "Entendido"; 💡 (crear **sin foto**) permite continuar. ℹ️ (stock=refill ADR-012, precio=monto único) van **inline** bajo cada campo (guía permanente, no bloquean). Degradación elegante: sin JS los formularios envían igual.
- **Verificado (2026-07-16):** `go build ./... && go test ./...` verde; smoke test end-to-end con Edge headless a **390 px** (viewport real medido, sin scroll horizontal): grid, login (303/401/cookie), CRUD con imagen (subida + servido estático + rechazo de no-imagen), mover de slot, eliminar, y pago (llave verde + monto único + copiar). Capturas en [`especificaciones/ui-web-v1-capturas/`](./especificaciones/ui-web-v1-capturas/).
- **Pendiente (no bloquea el piloto):** si se despliega multi-proceso, mover las sesiones a un store persistente/firmado; miniaturas con recorte/optimización; hoy la publicación en slot sin motor solo avisa (no oculta el producto en la web).

## 🏁 HITO (2026-07-16) · Ciclo completo funcionando de punta a punta
- **Compra real end-to-end validada:** web genera orden con monto único → cliente paga por **Bre-B** → el servicio de **conciliación por correo** (grabibot) detecta el pago solo → emite el **QR firmado (v2)** → la máquina (ESP32 + GM65) lo **verifica offline**, comprueba anti-reuso **persistente en NVS** y **dispensa**, confirmando la caída con el **sensor E18-D80NK**.
- **Firmware de producción:** `firmware/paso5b-jti-nvs/` (anti-reuso sobrevive apagones, validado en placa). Pendientes menores atados al RTC (poda de `jti`, `NOW` real).
- **Estado del proyecto:** Fase 1–2 (prototipo técnico) **COMPLETA**. Sigue Fase 2→3: **máquina física + unit economics + punto piloto**.

## ADR-016 · Dominio de la web (opciones — pendiente de elegir)
- **Fecha:** 2026-07-16 · **Estado:** PENDIENTE (decidir mañana).
- **Contexto:** la marca es **GRABI** (ADR-013). El dominio se ve en la máquina y al pagar (`dominio/M001`), así que corto y confiable ayuda.
- **Opciones evaluadas por Daniel:**
  - `grabi.com.co` — ~$20/año. Máxima confianza local en Colombia (.com.co es el estándar de negocio).
  - `grabi.net` — precio medio.
  - `grabi.lat` — ~$2/año. Corto, barato, temática Latam (misma familia que `napi.lat`).
  - `grabi.napi.lat` — **$0** (subdominio de `napi.lat`, que Daniel ya posee). Funciona ya, pero más largo y acopla la marca a NAPI.
- **Recomendación:** para el **piloto**, usar **`grabi.napi.lat` (gratis)** y no gastar aún; **o** `grabi.lat` ($2) si se quiere algo más corto/limpio desde ya. Reservar **`grabi.com.co`** para cuando el piloto valide y se escale en Colombia (proteger marca + confianza). Decisión final mañana.

## ADR-015 · Conciliación de pagos: implementación (IMAP, parser, matching, estados)
- **Fecha:** 2026-07-16
- **Autor:** Agente de Software (02).
- **Decisión:** Se implementa el servicio de conciliación de la [spec de Negocio](./negocio/spec-conciliacion-correo.md) con estas elecciones técnicas:
  - **Acceso al correo por IMAP** (no Gmail API) con la librería `github.com/emersion/go-imap/v2`. La spec §4 prefería Gmail API por OAuth/push, pero para el piloto grabibot ya usa **App Password** (ADR-013) y el canal es un **reenvío filtrado** al buzón; IMAP es más simple, sin flujo OAuth y sin dependencia de Google Cloud. El contrato de salida (`orden.pagada`) no cambia, así que migrar a Gmail API/webhook luego (spec §11) no afecta al resto.
  - **Poller** cada ~12 s (configurable, `-concil-interval`) sobre `UNSEEN FROM <remitente oficial>`, con **BODY.PEEK** (no marca leído al traer) y marca `\Seen` **tras** persistir. Reconexión perezosa si Gmail cierra la sesión.
  - **Parser** (`internal/bankmail`) sobre el **`text/plain`** decodificando **quoted-printable** y colapsando espacios; regex por campo de la [muestra](./negocio/muestra-correo-conciliacion.md). **Normalización del monto**: el correo real de Bancolombia usa formato **US** (`$2.00`, `$1,234.00` → coma=miles, punto=2 decimales `.00`); se descartan miles y decimales para casar por **entero de pesos**. Si el banco cambia el formato → `PARSE_FALLIDO` + alerta (el pago no se pierde).
  - **Matching** por **(máquina + monto único + ventana)**, tolerancia 0. `machine_id` se saca del texto `GRABI M00X` del correo (ADR-013/014), así que **no** depende de una-llave-por-máquina y escala. **Desambiguador** `d` ∈ [1,99] elegido para no colisionar con otras órdenes `pending` de la máquina.
  - **Idempotencia** por `Message-ID` en la tabla nueva `bank_movements` (auditoría de todos los abonos: `matched`/`orphan`/`parse_failed`/`discarded`/`conflict`). La transición `pending→paid` es **atómica** y descuenta stock en la misma transacción; solo dispara si la orden seguía `pending` (nunca dos QR por el mismo pago).
  - **Estados de orden** alineados con la spec §3: `pending|paid|dispensed|expired|canceled` + `paid_sim` (pruebas). Columnas nuevas `unique_amount`, `pay_window_expires_at`, `token`, `paid_at`, `bank_message_id` (migración idempotente por `ALTER TABLE` para la base del piloto).
  - **Reemplazo del pago simulado:** el flujo público pasa a `POST /m/{id}/pagar` (orden `pending` + monto único + pantalla de pago con auto-refresh `<meta refresh>`, sin JS, ADR-011bis). `simular-pago` queda **tras el flag `-allow-sim`** (nunca en producción, spec §8).
- **Separación de responsabilidades (spec §0):** la conciliación **solo confirma el pago**; la **firma** del JWT vive en el servidor (llave privada) vía la interfaz `Emitter`. El QR se emite exactamente en el punto donde antes actuaba `simular-pago`.
- **Seguridad:** allowlist estricta del remitente (`alertasynotificaciones@an.notificacionesbancolombia.com`); credenciales (App Password, llaves Bre-B) **solo desde `software/.env`** (git-ignored), jamás en el repo ni en argumentos. El `.eml` real con datos personales **no** se sube; el repo lleva un fixture **anonimizado** para los tests.
- **Verificado:** login IMAP a grabibot OK; parseo del correo real de Bancolombia (todos los campos); tests de matching/idempotencia/huérfano/allowlist y flujo web pago→QR.
- **Pendiente:** valor de la llave Bre-B por máquina en `.env` (`GRABI_BREB_KEY_M001`) para mostrarlo en la pantalla de pago (hoy cae al nombre del punto de venta "GRABI M001"); panel de movimientos/huérfanos; deploy con TLS.

### Addendum (2026-12-03) · Conciliación caída: Bancolombia cambió el remitente y el texto del correo (ADR-015/018)
- **Síntoma (confirmado en producción, 2026-12-03):** el pago llegó a la bandeja de grabibot pero el servidor registraba "0 correos" y ninguna orden se conciliaba.
- **Causa: tres fallos encadenados.**
  1. **Allowlist desactualizada:** Bancolombia ahora envía desde `alertasynotificaciones@ayn.notificacionesbancolombia.com` y `bankmail.Allowlist` solo tenía el remitente `@an.`.
  2. **Búsqueda IMAP de un solo remitente:** `concil.New` fijaba `sender: bankmail.Allowlist[0]`, así que aunque se agregara el remitente nuevo a la lista, el SEARCH nunca lo habría pedido. Esto explica los "0 correos".
  3. **Parser atado al texto viejo:** `reMachine` exigía `movimientos Bancolombia: GRABI M001`. El correo nuevo dice `Bancolombia: GRABI M001, recibiste un pago de ...` (sin "¡Listo! Todo salió bien con tus movimientos"). Arreglando solo 1 y 2, todos los pagos habrían caído en `PARSE_FALLIDO`. Se detectó al probar el parser con el cuerpo real del correo nuevo.
- **Arreglo (rama `fix/remitente-bancolombia-ayn`):**
  - `bankmail.Allowlist` = **dos direcciones exactas**, `@ayn.` (nueva) y `@an.` (se conserva por si el banco alterna). **Sin comodines de dominio ni de subdominio** (spec §7.1); el test rechaza variantes como otro usuario del mismo dominio, otro subdominio o un dominio que solo contenga el oficial.
  - Nuevo `imapmail.FetchUnseenFromAny`: una búsqueda por remitente, deduplicada por UID, sin resultados parciales si una falla. La conciliación (`concil.PollOnce`) y `dsp concil-login -list` la usan sobre **toda** la allowlist.
  - `reMachine` se ancla en `Bancolombia:` y no en `movimientos Bancolombia:`; casa con el formato viejo y con el nuevo. El resto de regex no cambió.
  - El log de arranque lista **todos** los remitentes: `conciliación: iniciada (poll cada ..., remitentes [a, b])`. Sirve para comprobar en producción qué se está buscando.
- **Seguridad:** el SEARCH de IMAP por `From` es de subcadena, pero el filtro duro sigue siendo `InAllowlist` sobre la dirección ya parseada y comparada exacta: un correo cuyo `From` solo contenga una dirección oficial se descarta (`discarded`). La idempotencia por `Message-ID` no cambia: aunque un correo apareciera en dos búsquedas, se concilia una sola vez.
- **Contrato del token y firmware:** **no se tocan.**
- **Verificado:** `go test ./...` con tests nuevos (allowlist exacta, búsqueda en todos los remitentes, deduplicación, log de arranque, parser con el cuerpo real anonimizado, y regresión de conciliación con el remitente nuevo más idempotencia). Los tests de `concil` requieren Postgres (`TEST_DATABASE_URL`) y se corrieron contra uno temporal.
- **Al desplegar:** los correos del remitente nuevo que ya están sin leer en la bandeja se procesarán en el primer ciclo. Los que ya no tengan una orden dentro de su ventana quedarán como `PAGO_HUERFANO` para revisión manual (por ejemplo los de pruebas anteriores). Pendiente: publicar la rama y validar con un pago real.
- **Doc por actualizar:** [`negocio/muestra-correo-conciliacion.md`](./negocio/muestra-correo-conciliacion.md) sigue describiendo el formato y el remitente viejos.

## ADR-014 · Bre-B: una llave por máquina en el piloto; atribución por referencia al escalar
- **Fecha:** 2026-07-14
- **Decisión:** En el piloto, **cada máquina tiene su propia llave Bre-B**. Nombre del punto de venta = **marca + machine_id** → formato **`GRABI M001`**. La llave de M001 ya fue registrada (Bancolombia).
- **Razón:** con 1 llave por máquina, un pago que llega a esa llave es, sin ambigüedad, de esa máquina → conciliación/atribución trivial en el piloto.
- **Límite conocido (no ignorar):** Bre-B **restringe el número de llaves por persona/cuenta**, así que una-llave-por-máquina **NO escala** a muchas máquinas. Confirmar con el banco el máximo de llaves permitidas.
- **Estrategia al escalar:** cuando haya varias máquinas por llave, atribuir por **monto único por orden** y/o **referencia** en la transferencia; a futuro, **QR dinámico Bre-B con referencia** o **webhook de agregador** para atribución exacta. La conciliación (Dept. 04/02) debe casar por `(máquina + monto/referencia)`, no solo por "a qué llave llegó".
- **Seguridad / dónde vive el valor:** los **valores de las llaves Bre-B NO van al repo** (es público). Se guardan en **configuración de la app** (mapa `machine_id → llave` en variables de entorno / secreto). Una llave de cobro no es secreta (solo sirve para *recibir*), pero es un identificador operativo y no se expone sin necesidad.
- **Nota para Dept. 02/04:** el backend necesita un **mapa `machine_id → llave Bre-B`** (config) para saber a qué llave debe llegar el pago de cada máquina y conciliar. M001 ya tiene la suya asignada (valor fuera del repo).

## ADR-013 · Marca: GRABI · correo de negocio: grabibot@gmail.com
- **Fecha:** 2026-07-14
- **Decisión:** La marca es **GRABI** (de "grab it" / *agárralo*). Backronym de respaldo: **G**et **R**eady **A**nd **B**uy **I**nstantly. Tagline: **"GRABI — escanea, paga, agárralo."**
- **Correo del negocio:** **grabibot@gmail.com** (creado para esto). **Es el buzón que vigila la conciliación por correo.**
- **Canal de conciliación del piloto (FUNCIONANDO 2026-07-14):** las alertas de Bancolombia llegan al **correo personal** de Daniel (no se cambia, para no desviar todo su banca al negocio). Un **filtro en Gmail personal reenvía a grabibot** SOLO los correos con asunto **"Alertas y Notificaciones"** que **contienen "GRABI"**. El servicio de conciliación lee **solo grabibot** (App Password, no la contraseña real).
- **Atribución por máquina gratis:** como la llave se llama **"GRABI M00X"**, ese texto viaja en la alerta → el parser atribuye el pago a la máquina por el `GRABI M00X` que aparezca en el correo. Escala sin depender de una llave por máquina.
- **Nota para Dept. 02/04:** el parser debe extraer de ese correo: **monto, remitente, hora y el `GRABI M00X`** (máquina). Casar con la orden por **máquina + monto único** dentro de una ventana de tiempo.
- **Llave Bre-B (registro):** punto de venta = "GRABI"; categoría = **Tiendas y mercados**; subcategoría = **Tiendas de barrio y minimercados**.
- **Pendiente:** verificar disponibilidad de dominio (`grabi.co` / `grabi.com.co` / alternativa) antes de fijar la web pública. La marca no cambia; solo el dominio exacto.
- **Nota de seguridad:** las credenciales del correo NO van al repo; el servicio de conciliación las lee vía variable de entorno / secreto (App Password de Gmail, no la contraseña principal).

## ADR-012 · Modelo de inventario: en el servidor, con recuento en el refill como verdad
- **Fecha:** 2026-07-14
- **Decisión:** El **inventario vive en la web/servidor** (stock por máquina). Se **descuenta con cada compra exitosa** (pago confirmado + QR emitido). En cada **reabastecimiento**, el admin **ingresa el conteo real** de cada producto desde el panel → eso resetea el estimado a la realidad. La máquina **NO** necesita conexión permanente ni cable a un PC para gestionar inventario.
- **Razón:** Encaja con el diseño **offline-first** (la máquina vende sin internet), es simple y barato, y el recuento en refill es el mecanismo correcto para corregir la deriva.
- **Matiz clave (asumido y aceptado):** la web sabe qué **cobró**, no qué **cayó físicamente**. El conteo del servidor es un **estimado que deriva** por: (a) QR pagados pero no escaneados/expirados, y (b) `DISPENSE_FAIL`. El **recuento en el refill es el ancla de verdad** que lo corrige periódicamente. Entre refills el estimado sirve para marcar agotados y evitar sobreventa en la web.
- **Alternativa descartada:** máquina conectada a un PC "siempre sincronizada" → rompe la ventaja offline y añade fricción operativa.
- **Mejora futura (opcional, NO bloquea):** **sync oportunista** — la máquina guarda un **log local** de dispensados y de cada `DISPENSE_FAIL`, y lo **sube cuando tenga wifi** (refill, hotspot del operario, wifi del punto). Da reconciliación exacta y visibilidad de fallos/reembolsos sin requerir conexión para vender. Resuelve la preocupación de "la máquina no puede reportar fallos".

### Funcionalidades a implementar (panel admin — futuro, Dept. 02 + 05)
- Gestión de inventario por máquina desde el panel: ver stock por slot/producto.
- **Descuento automático** de stock ante compra exitosa (integrar con el flujo de orden/pago).
- **Recarga de inventario en refill:** el admin escribe cuánto hay de cada producto → fija el conteo.
- (Futuro) Ingesta del **log de dispensados/fallos** de la máquina vía sync oportunista para reconciliar.
- (Futuro) Alertas de bajo stock y reporte de `DISPENSE_FAIL` para reembolsos.

## ADR-011bis · Frontend web: mantener server-rendered (Go templates), no SPA por ahora
- **Fecha:** 2026-07-14
- **Decisión:** La **página del cliente** sigue en **Go html/template** (server-rendered) + CSS/HTMX ligero. **No** se reescribe a Vue/React/Next.
- **Razón:** Es una página transaccional que el cliente abre en el celular frente a la máquina: prioridad = **carga rápida en 4G, despliegue simple (un binario + Caddy), bajo costo y bajo mantenimiento** para un fundador solo. Un SPA añade bundle de JS y complejidad de build/deploy justo donde no aporta.
- **Cuándo sí un framework:** el **panel admin** (app-like, interactivo, no crítico en latencia) — ahí Vue/React es razonable a futuro, como app aparte contra la API en Go. Si se busca "verse más pro", es tema de **estilo (Tailwind/CSS)**, no de framework.

## ADR-001 · Firma del token: Ed25519 (asimétrica)
- **Fecha:** 2026-07-14
- **Decisión:** Firmar el token de dispensado con **Ed25519**. Servidor tiene la privada; la máquina solo la pública.
- **Razón:** Si abren la máquina y extraen su memoria, **no pueden falsificar QR** (no tienen la privada). El ESP32 verifica en milisegundos (solo 1 verificación por venta). Firma de 64 bytes → QR compacto.
- **Alternativas descartadas:** HMAC-SHA256 (simétrica): la misma llave firma y verifica, así que si se extrae de la máquina se pueden crear QR ilimitados. ECDSA P-256: válida, pero Ed25519 es más simple y con librerías más limpias para micro (Monocypher).

## ADR-002 · Stack de backend: Go + SQLite→Postgres
- **Fecha:** 2026-07-14
- **Decisión:** Backend en **Go**, front ligero (templates/HTMX), **SQLite** en el piloto y **Postgres** al escalar.
- **Razón:** Binario único, barato de correr, ideal para firmar tokens y servir páginas rápidas. SQLite = cero costo y cero fricción para 1 máquina.
- **Alternativas descartadas:** SPA pesada (innecesaria y lenta en celular); Postgres desde el día 1 (sobredimensionado para el piloto).

## ADR-003 · Hardware base: ESP32 + GM65 + RTC DS3231
- **Fecha:** 2026-07-14
- **Decisión:** MCU **ESP32**, lector **GM65** (evaluar GM805/GM810 si hace falta más robustez), reloj **RTC DS3231**.
- **Razón:** Baratos, documentados, suficientes. El RTC permite validar la expiración (`exp`) sin internet.
- **Pendiente:** confirmar que el GM65 lee bien QR desde pantalla de celular en varios equipos.

## ADR-004 · Pagos: Bre-B por fases (correo → QR dinámico → webhook)
- **Fecha:** 2026-07-14
- **Decisión:** Empezar cobrando por **Bre-B** con conciliación por **notificación/correo** (monto único por orden para casar pago↔orden). Evolucionar a **QR dinámico** y luego a **API/webhook de un agregador** (Mono/Cobre/MOVii).
- **Razón:** Arrancar sin integración formal ni costo; migrar a algo escalable cuando el volumen lo pida.
- **Regla:** nunca confiar en el comprobante que muestra el cliente, solo en la notificación real de la cuenta del negocio.

## ADR-008 · Firmware: usar el módulo Ed25519 (SHA-512) de Monocypher, no el núcleo EdDSA (BLAKE2b)
- **Fecha:** 2026-07-14
- **Autor:** Agente de Firmware (03).
- **Decisión:** En la máquina, verificar la firma con `crypto_ed25519_check()` del módulo
  **opcional** `monocypher-ed25519` (EdDSA sobre curve25519 + **SHA-512**, RFC 8032). **No** usar
  `crypto_eddsa_check()` del núcleo de Monocypher, que por defecto usa **BLAKE2b**.
- **Razón:** El servidor firma con `crypto/ed25519` de Go = Ed25519 estándar (SHA-512). El núcleo
  de Monocypher con BLAKE2b **no es compatible** y daría `BAD_SIGNATURE` en tokens legítimos. Es
  un fallo sutil (mismo tamaño de firma, misma curva) que solo se ve al probar contra vectores reales.
- **Evidencia:** PoC en C (`firmware/poc-verificacion/`) contra los vectores oficiales da resultados
  **idénticos** al simulador del backend (02): `token-valido`→`OK`, `token-expirado`→`EXPIRED`,
  `token-firma-mala`→`BAD_SIGNATURE`, y anti-reuso `OK`→`ALREADY_USED`. Con esto la **arquitectura
  cripto queda validada en PC antes de comprar hardware** (objetivo del brief de firmware).
- **Nota para Dept. 02:** cualquier cambio del algoritmo de hash de la firma en el servidor debe
  reflejarse aquí; el par correcto es Go `ed25519` ⇔ Monocypher `crypto_ed25519_*`.

## ADR-009 · Producto piloto: mixto snacks + bebidas
- **Fecha:** 2026-07-14
- **Decisión:** El piloto vende **snacks empacados sellados + bebidas** (latas/botellas).
- **Razón:** Definición de Daniel. Más variedad y ticket que un solo tipo. Snacks empacados = baja fricción sanitaria (vienen sellados con registro del fabricante).
- **Impacto:**
  - **Hardware (01):** se requieren **canales de dos tamaños** (espiral para snack + canal/espiral reforzado para bebida). Mecánica algo más compleja; validar dispensado por tipo.
  - **Legal (07):** productos empacados de fábrica; el operador vende sellado. Confirmar requisitos de manipulación/rotulado para venta en expendedora; evitar productos que exijan cadena de frío estricta si no hay refrigeración en el piloto (definir si la máquina tendrá refrigeración para bebidas).
  - **Finanzas (07):** dos categorías de margen/rotación a modelar.
- **Pendiente derivado:** ¿la máquina piloto lleva **refrigeración** para bebidas? (afecta costo y consumo).

## ADR-010 · Figura jurídica inicial: persona natural
- **Fecha:** 2026-07-14
- **Decisión:** Arrancar el piloto como **persona natural** (RUT + registro mercantil), no SAS.
- **Razón:** Rápido y barato para validar 1 máquina. Se reevalúa pasar a SAS al escalar (protección patrimonial e imagen B2B).
- **Impacto:** habilita abrir cuenta/llave Bre-B de negocio y facturar. Negocio (07) prepara el checklist de trámites en Cali (RUT/DIAN, ICA municipal, facturación electrónica).

## ADR-011 · Comprar hardware mínimo del piloto
- **Fecha:** 2026-07-14
- **Decisión:** Comprar el **BOM mínimo** (ESP32 + GM65 + RTC DS3231 + 1 motor/espiral + sensor + fuente) para desbloquear el frente de Firmware y validar la lectura del QR real.
- **Razón:** La cripto ya está validada en PC (ADR-008); el siguiente cuello de botella es hardware. Lista de compra en `hardware/lista-compra-piloto.md`.

## ADR-006 · Tamaño del token → APROBADO adelgazar a v2 (quitar iss/iat)
- **Fecha:** 2026-07-14 · **Estado:** APROBADA por Daniel (era propuesta)
- **Decisión:** Se adopta el **contrato v2**: se eliminan `iss` e `iat` del payload. Con eso 2–3 items caben bajo el objetivo de ~300 chars del QR. El servidor sigue registrando `iat`/emisor en su BD, solo que no viajan en el token.
- **Acción requerida:** Software (02) actualiza `dsptoken` y **regenera los vectores**; Firmware (03) actualiza la PoC y re-verifica. Ver `especificaciones/contrato-token.md` v2.
- **Nota:** los vectores de prueba v1 quedan **obsoletos**.
- **Estado Software (02) — 2026-07-14:** HECHO. `dsptoken` y el CLI `dsp` migrados a v2 (payload `{mid,jti,exp,items}`, sin `iss`/`iat`, código `BAD_ISSUER` eliminado); tests verdes; vectores regenerados con el **mismo par de llaves** (la pública no cambia). Tamaño medido (jti de 11 chars): **1 item 239 · 2 items 258 chars**, holgado bajo el objetivo de ~300 del §6 (antes v1: 2 items = 318). Falta solo la validación con el GM65 real (Firmware/Hardware).
- **Estado Firmware (03) — 2026-07-14:** HECHO. PoC (`firmware/poc-verificacion/`) migrada a v2: eliminado el paso `iss` y el código `R_BAD_ISSUER`; orden de verificación firma→`mid`→`exp`→`jti` (§5 v2). Re-compilada (MSVC en el PC de Daniel; añadido `run-poc.ps1` para Windows además de `run-poc.sh`) y re-verificada contra los vectores v2 regenerados por 02 → resultados **idénticos** al backend: `token-valido`→`OK`, `token-expirado`→`EXPIRED`, `token-firma-mala`→`BAD_SIGNATURE`, reuso→`ALREADY_USED`. La llave pública `k1` no cambió, así que sigue siendo compatible. Pendiente único: validación óptica con GM65 real (bloqueada por hardware).
- **Contexto original del hallazgo (agente 02):**
- **Autor:** Agente de Software (02).
- **Hallazgo:** Con el contrato v1 (JWT/JSON + Ed25519), medido con `dsp` sobre un `jti`
  realista de 14 chars:
  - 1 item → **299** chars (justo dentro del objetivo de ~300 del §6).
  - 2 items → **318** chars (el propio ejemplo del contrato ya usa 2 items).
  - 3 items → 337 · 5 items → 374.
  - Desglose fijo: header 51 + firma 86 + 2 puntos = 139. Cada item añade ~19 chars.
    El `payload` base (1 item) son 160 chars; pesan `iss:"dispensadoras.co"` (24 chars) e `iat`.
- **Implicación:** un pedido normal (2+ productos) genera un QR más denso (~versión 16–17,
  ECC M, en modo byte). Probablemente legible en pantalla de celular por el GM65, pero hay
  que **confirmarlo con hardware** (checklist del contrato §11).
- **Opciones (para decidir con Dept. 03):**
  1. **Aceptar v1 como está** y limitar nº de items por orden (p. ej. ≤2–3) — cero código extra.
  2. **v2 "JSON adelgazado"** (sigue siendo JWT, cambio menor): quitar `iss` (es constante, la
     máquina ya lo asume) y `iat` (solo auditoría; la máquina solo necesita `exp`). Ahorra
     ~40 chars → 2 items caben < 300 con holgura. Requiere versionar el contrato.
  3. **v2 binario COSE/CBOR** (lo que anticipa el §6): el más compacto, pero más trabajo de
     implementación en el ESP32.
- **Recomendación del agente 02:** validar primero con el GM65 real (opción 1 sin código). Si
  se necesita margen, la opción 2 es barata y suficiente para el piloto; reservar COSE/CBOR
  para cuando los pedidos crezcan. **No se cambia el contrato hasta que Daniel decida.**
- **Postura del agente 03 (Firmware):** de acuerdo con 02. El tamaño del QR es un problema de
  **lectura óptica** (depende del GM65 + brillo de pantalla), no de cómputo: verificar el token
  cuesta lo mismo con 1 o 5 items. Prioridad: **medir con el GM65 real** (checklist §11) antes de
  tocar el contrato. Si hace falta margen, la **opción 2 ("JSON adelgazado")** es trivial en el
  firmware (la máquina ya asume `iss` constante y solo necesita `exp`, no `iat`) y no añade
  dependencias; **COSE/CBOR (opción 3) sí es más código en el ESP32** (parser CBOR + firma sobre
  bytes) — reservarla para cuando el volumen/tamaño lo exija. Mientras tanto, el firmware acepta v1
  sin cambios: la PoC ya verifica el ejemplo de 2 items del contrato correctamente.

## ADR-007 · Ciudad del piloto: Cali
- **Fecha:** 2026-07-14
- **Decisión:** El **piloto** (primera máquina y primer punto) se hará en **Cali**.
- **Razón:** Definición del fundador (Daniel). Fija el contexto local para trámites municipales (**ICA**), prospección de puntos (Dept. 06) y logística (Dept. 05).
- **Impacto:** las llaves/cuentas Bre-B se abren igual a nivel nacional (sin diferencia por ciudad); lo local es tributación municipal y captación de puntos.

## ADR-005 · Contrato del token como fuente de verdad versionada
- **Fecha:** 2026-07-14
- **Decisión:** La interfaz Software↔Firmware vive en `especificaciones/contrato-token.md`, versionada. Cambios ⇒ nueva versión + entrada aquí.
- **Razón:** Evita que los dos frentes se desincronicen trabajando en paralelo.

---

## Decisiones pendientes (por tomar)
- [x] **Producto piloto** → mixto snacks + bebidas (ADR-009).
- [x] **Figura jurídica** → persona natural (ADR-010).
- [x] **Ventana de expiración** del token → 5 min (300 s), configurable en servidor (contrato v2).
- [x] **¿Refrigeración en la máquina piloto?** → **NO** (ADR-019). Bebidas estables a temperatura ambiente.
- [x] **Canales del piloto** → **4** (ADR-019). **Mecanismo** → espiral tradicional (ADR-019).
- [x] **Nombre** de la marca → **GRABI** (ADR-013).
- [x] **Dominio** de la web → **`grabi.napi.lat`** (ADR-019). `grabi.lat`/`grabi.com.co` para cuando se escale.
- [x] **Entidad/llave Bre-B del piloto** → **Bancolombia**; llave de **M001** registrada como "GRABI M001" (una llave por máquina, ADR-014). Valor guardado en config, fuera del repo.
- [x] **Hosting / despliegue** → **AWS pay-on-demand** con **CI/CD (GitHub Actions → AWS)** (ADR-020). Descartados VPS fijos (Hostinger ~$70k, HostGator ~$35k/mes). **Servicio AWS concreto → EC2 pequeña + Docker Compose (ADR-021)**, tras descartar App Runner (cerrado a clientes nuevos el 2026-04-30) por control total y costo casi nulo en el piloto. **Pipeline montado**: CI/CD continuo a la EC2 vía SSM + OIDC (build sostenido por swap de 2 GB). **Backups `pg_dump`→S3 diferidos para el MVP** (ADR-021 addendum). **✅ Desplegado y vivo en `grabi.napi.lat` (2026-07-25).**
- [~] **Agregador Bre-B** → **diferido** (ADR-019): la conciliación por correo basta para el MVP. Comparativa lista para cuando se retome: [`negocio/agregadores-bre-b-comparativa.md`](./negocio/agregadores-bre-b-comparativa.md).
- [~] **Legal / trámites** (RUT/DIAN/facturación/sanidad) → **diferidos** para 1 máquina (ADR-019); formalizar antes de escalar.
- [ ] **Número de WhatsApp público** para la landing → hoy se define con `GRABI_WHATSAPP` en el `.env` (el botón alterno ya aparece solo cuando existe, ADR-024 / `landing-v2.md` §9). **Pendiente evolucionarlo a editable desde el panel admin** (ver siguiente punto), para no depender del `.env`/redeploy al cambiarlo.
- [ ] **Ajustes editables desde el panel admin (sin `.env`/redeploy)** — dirección de "configuración desde el panel": empezar por el **número de WhatsApp** (global) y converger con el **panel de Configuración por máquina** de ADR-022 (llave Bre-B por máquina, nº de canales, activar/desactivar, nombre, `kid`). Objetivo: operar y dar de alta sin tocar el `.env` ni redeployar.
- [ ] **Soporte al cliente en la máquina — chatbot SIN humano, SIN WhatsApp** que atienda al usuario ante **fallos de envío/dispensado, reembolsos y dudas** durante/después de la compra, y **registre cada caso en la BD** (nueva tabla, ej. `support_tickets`, ligada a `machine_id`/`jti`/`order` cuando aplique). Es autoservicio (respuestas guionadas, sin asistencia humana en vivo); alimenta soporte/operación y auditoría. Definir spec propia cuando se priorice.
- [x] **Branding / identidad visual v1** → guía en [`especificaciones/identidad-visual-v1.md`](./especificaciones/identidad-visual-v1.md). **Marca compacta = Ruta B** (punto verde en visor de escaneo, §3). Assets digital-first (favicon set, íconos de app, OG, manifest) **producidos y cableados** en el sitio (`static/brand/` + `<head>` de `base.html`, PR #4 `feature/branding`). Branding **físico HECHO**: piezas por máquina en `kit.zip` (ADR-026) y **hoja de imposición 1:1 para la imprenta de vinilo** con las 6 piezas y las guías de kiss-cut (ADR-027, §8.1). Pendiente si una imprenta lo exige: PDF/X-1a de verdad (perfil CMYK incrustado + tipografías en curvas).
- [ ] **Producto piloto concreto** (4 productos: qué snacks + bebidas) → define precios y surtido.
- [ ] **Precios** por producto (salen del unit economics).
- [x] **Landing pública** (home en `/` de `grabi.napi.lat`) + **captura de interesados** en una sección "Interesados" del admin (semilla de CRM). **HECHA y en producción** (ADR-023/024): landing v2, tabla `leads` persistida (`space_type` validado), y `GET /admin/leads` protegido. Opcional a futuro (no bloquea): estados del lead (nuevo/contactado/descartado) y notas.
