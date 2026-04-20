# Contextree CLI

**Una herramienta educativa para explorar, documentar y validar arquitectura de proyectos en Go, con énfasis en Arquitectura Hexagonal.**

> ⚠️ **Estado**: Proyecto de aprendizaje en desarrollo activo. Funcionalidad core estable; tests y optimizaciones pendientes.

---

## 🎯 Propósito y Contexto

### ¿Por qué existe Contextree?

Contextree nace de una necesidad real en entornos corporativos: **documentar y validar arquitectura de forma clara y automática**.

En muchas empresas, los reportes técnicos deben incluir:
- Estructura de carpetas y jerarquía del proyecto
- Descripción de capas arquitectónicas
- Dependencias entre módulos
- Convenciones aplicadas

Crear esta documentación manualmente es tedioso y propenso a errores. **Contextree la automatiza.**

### Caso de uso educativo

Este proyecto fue creado como un **ejercicio de aprendizaje** para:

1. **Practicar Arquitectura Hexagonal** en Go
   - Separación clara de puertos (input/output)
   - Independencia del dominio
   - Inversión de dependencias
   - Adapters intercambiables (providers de IA: Gemini, OpenAI, Groq)

2. **Simular un caso real empresarial**
   - Múltiples perfiles de validación arquitectónica (como distintos estándares corporativos)
   - Integración con IA para enriquecer documentación
   - Generación de reportes en múltiples formatos (CLI, JSON, Markdown, DOCX)

3. **Demostrar cómo documentar arquitectura**
   - Estructura del proyecto mismo sigue hexagonal
   - Puede analizar otros proyectos y detectar patrones
   - Genera documentos que explican capas y dependencias

### Lo que esto enseña

Al usar y estudiar Contextree, verás en acción:
- **Puertos claros**: entrada (CLI commands), salida (renderers)
- **Lógica de dominio**: análisis de arquitectura, reglas de validación
- **Adapters intercambiables**: múltiples providers de IA sin afectar core
- **Configuración flexible**: perfiles personalizables en YAML
- **Testing de arquitectura**: validación de patrones hexagonales

---

## Requisitos

- Go 1.22+ (o la version definida en go.mod)

## Ejecucion rapida

Desde `cmd/contextree`:

```bash
go run main.go <comando> <path> [flags]
```

Desde la raiz del repo:

```bash
go run ./cmd/contextree <comando> <path> [flags]
```

## Comandos disponibles

### 1) scan

Muestra la estructura de carpetas y archivos del proyecto.

Argumentos:

- `<path>`: ruta del directorio a escanear.
- Ejemplos de `<path>`:
  - `.`: directorio actual.
  - `C:/Users/ctellez/Downloads/TREE`: ruta absoluta.
  - `../mi-proyecto`: ruta relativa.

Uso:

```bash
contextree scan [path] [flags]
```

Flags del comando:

- `--depth int`: profundidad maxima del arbol. Default: `-1` (sin limite).
- `--ignore strings`: nombres de archivos/carpetas a ignorar.
- `-o, --output string`: formato de salida (`cli`, `json`, `md`).
- `--pretty`: aplica formato legible si `--output json`.
- `--out string`: guarda la salida en un archivo.

Ejemplos:

```bash
contextree scan .
contextree scan . --depth 2
contextree scan . --ignore node_modules --ignore .git
contextree scan . -o md
contextree scan C:/Users/ctellez/Downloads/TREE -o json --pretty --out ./reports/scan.json
```

Cuando usar cada ejemplo:

- `contextree scan .`: cuando ya estas ubicado en la carpeta del proyecto.
- `contextree scan C:/...`: cuando ejecutas el comando desde otra carpeta.
- `--out`: cuando quieres persistir el resultado en disco.

### 2) analyze

Analiza la arquitectura detectada del proyecto y muestra diagnostico.

Argumentos:

- `<path>`: ruta del directorio a analizar.
- `.` significa "analiza el directorio actual".

Uso:

```bash
contextree analyze [path] [flags]
```

Flags mas usados en `analyze`:

- `-o, --output`: `cli`, `json`, `md`.
- `--pretty`: solo para `json`.
- `--profile`: perfil de analisis (`agnostic`, `hexagonal-strict`, etc.).
- `--profile-config`: ruta del YAML de perfiles.
- `--ai`: `off`, `explain`, `full`.
- `--ai-strict`: bloquea fallback a mock.
- `--out`: guarda salida en archivo.

Ejemplos:

```bash
contextree analyze .
contextree analyze C:\Users\ctellez\Downloads\TREE -o cli
contextree analyze . -o json --pretty
contextree analyze . --profile hexagonal-strict
contextree analyze . --profile my-team
contextree analyze . --profile my-team --profile-config ./configs/contextree.yaml
```

### 3) docgen

Genera documentacion completa: estructura + analisis.

Argumentos:

- `<path>`: ruta del directorio a documentar.
- `.` significa "documenta el directorio actual".

Uso:

```bash
contextree docgen [path] [flags]
```

Flags mas usados en `docgen`:

- `-o, --output`: `cli`, `json`, `md`.
- `--pretty`: solo para `json`.
- `--profile` y `--profile-config`: perfil y YAML de perfiles.
- `--ai`: `off`, `explain`, `full`.
- `--ai-readme`: ruta de salida del markdown IA.
- `--ai-docx`: ruta de salida DOCX IA (flujo sin plantilla o fallback).
- `--template`: ruta de plantilla `.docx`.
- `--template-docx`: ruta de salida DOCX cuando usas plantilla.
- `--out`: guarda la salida principal del comando.

Ejemplos:

```bash
contextree docgen .
contextree docgen . -o md --out reporte.md
contextree docgen . -o json --pretty --out reporte.json
contextree docgen . --profile clean-strict
contextree docgen . --profile clean-strict --profile-config ./configs/cliente-a.yaml
contextree docgen . --ai full --template ./docs/templates/architecture-template.docx --template-docx ./docs/architecture-institucional.docx
```

Interpretacion rapida:

- `--out` guarda la salida principal del comando.
- `--ai-readme`, `--ai-docx`, `--template-docx` controlan artefactos IA adicionales.
- si usas `--template`, el DOCX final se arma respetando la estructura de la plantilla.

## Flags globales (aplican a scan, analyze y docgen)

- `-o, --output string`: formato de salida. Valores validos: `cli`, `json`, `md`. Default: `cli`.
- `--pretty`: aplica formato bonito cuando `output=json`.
- `--out string`: guarda la salida en archivo.
- `--profile string`: perfil de validacion arquitectonica.
- `--profile-config string`: ruta del archivo YAML de perfiles para el ambiente actual.
- `--ai string`: activa AI Enricher en modo `off`, `explain` o `full`.
- `--ai-strict`: exige provider real; si no hay API key/provider valido falla y no usa mock.
- `--template string`: ruta a una plantilla `.docx` para generar documentacion basada en estructura institucional.
- `--ai-readme string`: ruta de salida para markdown enriquecido por IA.
- `--ai-docx string`: ruta de salida para documento `.docx` enriquecido por IA.
- `--template-docx string`: ruta de salida para el `.docx` generado cuando usas `--template`.

Fallback por variable de entorno:

- `CONTEXTREE_PROFILE`: perfil de arquitectura cuando no se pasa `--profile`.
- `CONTEXTREE_PROFILE_CONFIG`: ruta de YAML de perfiles cuando no se pasa `--profile-config`.

Orden de precedencia para cargar perfiles:

1. `--profile`
2. `CONTEXTREE_PROFILE`
3. `default_profile` en YAML (si existe)
4. `agnostic`

Orden de precedencia para cargar archivo de perfiles:

1. `--profile-config`
2. `CONTEXTREE_PROFILE_CONFIG`
3. rutas por defecto (`configs/contextree.yaml`, etc.)

Si `--output` recibe un valor invalido (por ejemplo `xml`), la ejecucion falla con error explicito.

## Banner

El CLI muestra un banner ASCII al inicio de la ejecucion normal (una sola vez por proceso).

No se muestra en:

- `--help`
- `help`
- `completion`

## Ayuda integrada

```bash
contextree --help
contextree scan --help
contextree analyze --help
contextree docgen --help
```

## Notas de comportamiento actual

- `analyze` y `docgen` hacen scan completo internamente (profundidad `-1`) para detectar capas correctamente.
- En salida `cli`, el bloque de analisis esta alineado a la izquierda para lectura limpia.
- `docgen -o json` genera un unico objeto JSON con dos secciones principales: `tree` y `analysis`.

## Evaluacion empresarial (anti-sesgo)

El analizador ahora evita decisiones binarias rigidas y muestra evidencia de forma mas transparente:

- Detecta candidatos de arquitectura (no solo una etiqueta) con `score` y `confidence`.
- El tipo final se selecciona por mayor afinidad, pero se muestran alternativas cercanas para evitar sesgo por una sola regla.
- Reglas como `app_depends_on_domain`, `ports_exist` e `infra_depends_on_app` fueron suavizadas para no marcar como error patrones validos en estilos distintos.
- El resultado se basa en combinacion de estructura + imports, no solo en nombres de carpetas.

## Perfiles de arquitectura

Perfiles incorporados:

- `agnostic`: analisis descriptivo y no estricto.
- `hexagonal-strict`: exige puertos explicitos, dominio independiente y adapters definidos.
- `clean-strict`: valida dependencias estrictas por capas (clean architecture).
- `flex`: permite variaciones y prioriza errores graves.

Cada perfil puede:

- Activar o desactivar reglas.
- Reemplazar severidad por regla (`error`, `warning`, `info`).
- Definir opciones por regla (`options`).
- Excluir rutas globales o por regla (`exclude`).
- Relajar severidades (`relaxed`).

## YAML de perfiles personalizados

Archivo esperado por defecto: `configs/contextree.yaml`.

Reglas de rutas para `--profile-config`:

- Acepta rutas absolutas y relativas.
- Si pasas ruta relativa, se resuelve desde el directorio actual donde ejecutas el comando.
- Si pasas solo el nombre del archivo (por ejemplo `contextree.yaml`), el archivo debe existir en el directorio actual.

Tambien puedes apuntar a un archivo especifico sin mover archivos:

```bash
contextree analyze . --profile my-team --profile-config ./configs/local.yaml
contextree analyze . --profile ci-gate --profile-config ./configs/ci.yaml
contextree analyze . --profile cliente-a --profile-config ./configs/clientes/cliente-a.yaml

# AI explain (no altera score ni reglas)
contextree analyze . --ai explain

# AI full (genera README.ai.md y architecture.ai.docx)
contextree analyze . --ai full

# AI full + rutas personalizadas
contextree docgen . --ai full --ai-readme ./docs/ARCHITECTURE.md --ai-docx ./docs/ARCHITECTURE.docx
```

Usando variable de entorno (sin flag):

```powershell
$env:CONTEXTREE_PROFILE_CONFIG = "C:\configs\contextree-ci.yaml"
$env:CONTEXTREE_PROFILE = "ci-gate"
go run main.go analyze .
```

En CI (ejemplo conceptual):

```bash
export CONTEXTREE_PROFILE=ci-gate
export CONTEXTREE_PROFILE_CONFIG=./configs/ci.yaml
contextree analyze .
```

Soporta esta estructura:

```yaml
default_profile: agnostic

profiles:
  my-team:
    description: Perfil corporativo
    exclude:
      - vendor/
      - generated/
    rules:
      domain_independence: error
      mixed_responsibility:
        severity: warning
        options:
          allow_analyzer_os: true
        exclude:
          - internal/application/analyze/

analysis:
  default_profile: agnostic
  profiles:
    custom-audit:
      rules:
        ports_exist: error
```

Notas:

- `domain_independence: error` es sintaxis corta valida.
- Tambien se acepta sintaxis extendida con `enabled`, `severity`, `options`, `exclude`, `relaxed`.
- Si una regla nueva se agrega al sistema, queda activa por defecto, por lo que no es necesario modificar perfiles existentes.

## AI Enricher

Contextree incluye una capa de enriquecimiento IA desacoplada de la validacion principal.

Resiliencia y eficiencia:

- `docgen --ai` usa una sola llamada por ejecucion para generar el documento completo.
- Cuando usas `--template`, el documento completo se genera en una sola respuesta y luego se distribuye en las secciones del Word.
- La capa IA reintenta automaticamente ante `503`, timeouts y `429` con backoff exponencial o `retryDelay` si el proveedor lo devuelve.
- En consola se informa el provider usado y si hubo fallback o reintentos.
- El contexto enviado a IA se recorta para reducir tokens y evitar saturacion.

Flujo:

- `analyze --ai` -> auditoria tecnica con evidencia, riesgos y recomendaciones.
- `docgen --ai` -> documentacion tecnica explicativa, narrativa y educativa.
- `renderer` -> adapta la salida a Markdown/DOCX.

Principios:

- No reemplaza `AnalysisResult`.
- No modifica score, issues ni validaciones criticas.
- Solo agrega explicaciones y documentacion tecnica.
- Evita repetir literalmente score/listas de capas/issues del analizador base.
- Aporta interpretacion arquitectonica, riesgos de escala y recomendaciones accionables.

Modos `--ai`:

- `off`: desactiva enriquecimiento IA (equivalente a no usar `--ai`).
- `explain`: en `analyze`, produce analisis tecnico; en `docgen`, produce documentacion explicativa.
- `full`: en `analyze`, profundiza la auditoria; en `docgen`, genera el documento tecnico completo.

Secciones objetivo del analisis IA (`analyze --ai`):

- Vision arquitectonica
- Analisis tecnico profundo
- Riesgos reales
- Recomendaciones accionables
- Decisiones arquitectonicas implicitas detectadas
- Posibles evoluciones del sistema

Secciones objetivo de la documentacion IA (`docgen --ai`):

- Descripcion general del sistema
- Arquitectura del sistema
- Estructura del proyecto
- Flujo del sistema
- Uso de puertos y adaptadores
- Integracion con Inteligencia Artificial
- Decisiones de diseno relevantes
- Extensibilidad del sistema

Contexto que recibe la IA (entrada enriquecida):

- Estructura del proyecto (tree) con rutas reales.
- Grafo de dependencias por imports relevantes.
- Archivos representativos por capa detectada.
- Evidencia de reglas con rutas concretas.
- Reglas activas del perfil aplicado.
- Clasificacion contextual de hallazgos (incluyendo casos "aceptable con observacion").

Artefactos automáticos para `full`:

- Markdown: `<path>/README.ai.md` (si no pasas `--ai-readme`).
- DOCX: `<path>/architecture.ai.docx` (si no pasas `--ai-docx`).
- DOCX con plantilla: `<path>/architecture.template.ai.docx` (si no pasas `--template-docx` ni `--ai-docx`).

Si pasas `--template <plantilla.docx>`, el DOCX se genera respetando la estructura original del Word:

- Se leen los headings del documento plantilla.
- No se modifican los títulos.
- No se agregan secciones nuevas.
- El contenido insertado debajo de cada heading se escribe como texto normal, no como Markdown.

La ruta de `--template` puede ser absoluta o relativa. Si pasas solo el nombre del archivo, el comando lo busca en el directorio de trabajo actual desde el que ejecutas `contextree`.

Reglas de rutas para salidas IA:

- `--ai-readme`, `--ai-docx`, `--template-docx` aceptan rutas absolutas y relativas.
- Si usas ruta relativa, se resuelve desde el directorio actual de ejecucion.
- Si no pasas flags de salida, los archivos se crean en `<path>` (el proyecto analizado/documentado).

Este modo se usa para documentacion institucional o formatos corporativos ya definidos.

En `--output=json`, el resultado incluye un bloque adicional `ai` para consumo estructurado.

### Providers IA (pluggable)

La capa IA soporta proveedores intercambiables sin acoplar `analyze` con tecnologia externa.

Providers disponibles:

- `gemini` (real, recomendado)
- `groq` (real, economico/rapido para prompts cortos)
- `openai` (real)
- `mock` (tests/fallback)

Configuracion por YAML:

```yaml
ai:
  provider: groq
  model: llama-3.1-8b-instant
  fallback_chain:
    - gemini
    - mock
  fallback_to_mock: false
```

Seleccion por variable de entorno:

- `CONTEXTREE_AI_PROVIDER` (ej: `gemini`, `groq`, `openai`, `mock`)
- `CONTEXTREE_AI_MODEL` (ej: `gemini-2.5-flash-lite`, `llama-3.1-8b-instant`)
- `GEMINI_API_KEY` (o el nombre definido en `ai.api_key_env`)
- `GROQ_API_KEY` (si usas provider `groq`)
- `CONTEXTREE_AI_FALLBACK_CHAIN` (ej: `gemini,mock`)
- `CONTEXTREE_AI_FALLBACK_MOCK` (`true`/`false`)

Precedencia:

1. Variables de entorno AI
2. Configuracion YAML `ai`
3. Default interno del modulo (`provider=gemini`, `model=gemini-2.5-flash-lite`)

Si el provider configurado falla y `fallback_to_mock=true`, el sistema usa `mock` para no bloquear la ejecucion.

Tambien puedes definir fallback encadenado real->real->mock con `fallback_chain` (YAML) o `CONTEXTREE_AI_FALLBACK_CHAIN` (env), por ejemplo: `groq -> gemini -> mock`.

Cuando el sistema cae en `mock` durante `--ai explain` o `--ai full`, Contextree agrega un warning visible:

- `AI funcionando en modo mock. Salida no representa analisis real.`

Con `--ai-strict`, ese fallback queda deshabilitado.

Recomendacion para uso corporativo:

- Tratar la salida como diagnostico asistido (no verdad absoluta).
- Ajustar umbrales y reglas por dominio de negocio/equipo.
- Usar evidencia reportada en `Issues` y `Candidates` para decisiones de arquitectura.

## Ejemplos completos de ejecucion y flags

Esta seccion resume todas las formas de ejecucion soportadas por el CLI y ejemplos concretos para cada flag.

### 1) Formas de invocar el binario

Desde `cmd/contextree`:

```bash
go run main.go <comando> <path> [flags]
```

Desde la raiz del repo:

```bash
go run ./cmd/contextree <comando> <path> [flags]
```

Con binario compilado:

```bash
contextree <comando> <path> [flags]
```

### 2) Flags globales: todas las posibilidades con ejemplo

- `-o, --output cli|json|md` (aplica a `scan`, `analyze`, `docgen`):

```bash
contextree analyze . --output cli
contextree analyze . --output json
contextree analyze . --output md
```

- `--pretty` (solo tiene efecto con `--output json`):

```bash
contextree scan . --output json --pretty
```

- `--out <archivo>` (guardar salida en archivo):

```bash
contextree docgen . --output md --out ./docs/docgen.md
```

- `--profile <nombre>` (perfil de analisis):

```bash
contextree analyze . --profile agnostic
contextree analyze . --profile hexagonal-strict
contextree analyze . --profile clean-strict
contextree analyze . --profile flex
contextree analyze . --profile my-team
```

- `--profile-config <ruta-yaml>` (archivo de perfiles):

```bash
contextree analyze . --profile my-team --profile-config ./configs/contextree.yaml
```

- `--ai off|explain|full`:

```bash
contextree analyze . --ai off
contextree analyze . --ai explain
contextree analyze . --ai full
```

- `--ai-strict` (solo relevante cuando usas `--ai`):

```bash
contextree analyze . --ai full --ai-strict
```

- `--ai-readme <ruta-md>` (solo relevante en `docgen --ai full`):

```bash
contextree docgen . --ai full --ai-readme ./docs/README.ai.md
```

- `--ai-docx <ruta-docx>` (salida DOCX IA general):

```bash
contextree docgen . --ai full --ai-docx ./docs/architecture.ai.docx
```

- `--template <ruta-docx-plantilla>` (flujo institucional con plantilla):

```bash
contextree docgen . --ai full --template ./docs/templates/architecture-template.docx
```

- `--template-docx <ruta-docx-salida>` (salida especifica del flujo con plantilla):

```bash
contextree docgen . --ai full --template ./docs/templates/architecture-template.docx --template-docx ./docs/architecture-institucional.docx
```

Nota importante sobre `--template`:

- Puedes pasar ruta absoluta o relativa.
- Si pasas solo el nombre (por ejemplo `--template plantilla.docx`), el archivo debe existir en el directorio actual desde donde ejecutas el comando.

### 3) Comando scan: ejecuciones posibles

- Basico:

```bash
contextree scan .
```

- Con profundidad:

```bash
contextree scan . --depth 2
```

- Sin limite de profundidad:

```bash
contextree scan . --depth -1
```

- Ignorando multiples rutas/nombres:

```bash
contextree scan . --ignore node_modules --ignore .git --ignore dist
```

- En markdown:

```bash
contextree scan . --output md
```

- En json bonito y guardado en archivo:

```bash
contextree scan . --output json --pretty --out ./reports/scan.json
```

### 4) Comando analyze: ejecuciones posibles

- Basico:

```bash
contextree analyze .
```

- Formatos de salida:

```bash
contextree analyze . --output cli
contextree analyze . --output md
contextree analyze . --output json --pretty
```

- Con perfil:

```bash
contextree analyze . --profile clean-strict
```

- Con perfil personalizado desde YAML:

```bash
contextree analyze . --profile my-team --profile-config ./configs/contextree.yaml
```

- IA explain (auditoria asistida):

```bash
contextree analyze . --ai explain
```

- IA full (auditoria mas profunda):

```bash
contextree analyze . --ai full
```

- IA strict (falla si no hay provider real):

```bash
contextree analyze . --ai full --ai-strict
```

- Guardando resultado en archivo:

```bash
contextree analyze . --output md --out ./reports/analyze.md
```

### 5) Comando docgen: ejecuciones posibles

- Basico:

```bash
contextree docgen .
```

- Salida markdown/json:

```bash
contextree docgen . --output md --out ./docs/docgen.md
contextree docgen . --output json --pretty --out ./docs/docgen.json
```

- Con perfil:

```bash
contextree docgen . --profile hexagonal-strict
```

- Con perfil + YAML personalizado:

```bash
contextree docgen . --profile cliente-a --profile-config ./configs/cliente-a.yaml
```

- IA explain:

```bash
contextree docgen . --ai explain
```

- IA full (artefactos automaticos README.ai.md + DOCX):

```bash
contextree docgen . --ai full
```

- IA full con rutas personalizadas de artefactos:

```bash
contextree docgen . --ai full --ai-readme ./docs/ARCHITECTURE.md --ai-docx ./docs/ARCHITECTURE.docx
```

- IA full con plantilla DOCX institucional:

```bash
contextree docgen . --ai full --template ./docs/templates/architecture-template.docx
```

- IA full con plantilla + salida DOCX explicita:

```bash
contextree docgen . --ai full --template ./docs/templates/architecture-template.docx --template-docx ./docs/architecture-institucional.docx
```

- IA full con plantilla usando solo nombre de archivo (requiere estar en el directorio que contiene el template):

```bash
contextree docgen . --ai full --template architecture-template.docx
```

### 6) Precedencia de salida DOCX cuando usas plantilla

Si ejecutas `docgen --ai full --template ...`, la ruta final del DOCX se resuelve asi:

1. `--template-docx` (si se pasa)
2. `--ai-docx` (si se pasa y no hay `--template-docx`)
3. `<path>/architecture.template.ai.docx` (default)

### 7) Ayuda rapida por comando

```bash
contextree --help
contextree scan --help
contextree analyze --help
contextree docgen --help
```

### 8) Tabla de referencia rapida (comando | flag | ejemplo | efecto)

| Comando | Flag | Ejemplo | Efecto |
|---|---|---|---|
| `scan` | _(sin flags)_ | `contextree scan .` | Muestra estructura basica del proyecto. |
| `scan` | `--depth` | `contextree scan . --depth 2` | Limita la profundidad del arbol. |
| `scan` | `--ignore` | `contextree scan . --ignore node_modules --ignore .git` | Excluye rutas/nombres del arbol. |
| `scan` | `--output md` | `contextree scan . --output md` | Renderiza el arbol en Markdown. |
| `scan` | `--output json --pretty` | `contextree scan . --output json --pretty` | Devuelve JSON identado para lectura humana. |
| `scan` | `--out` | `contextree scan . --output json --out ./reports/scan.json` | Guarda la salida en archivo. |
| `analyze` | _(sin flags)_ | `contextree analyze .` | Detecta arquitectura y emite diagnostico. |
| `analyze` | `--output cli` | `contextree analyze . --output cli` | Muestra resultado en consola. |
| `analyze` | `--output md` | `contextree analyze . --output md` | Genera reporte de analisis en Markdown. |
| `analyze` | `--output json --pretty` | `contextree analyze . --output json --pretty` | Entrega analisis en JSON formateado. |
| `analyze` | `--profile` | `contextree analyze . --profile clean-strict` | Aplica reglas del perfil seleccionado. |
| `analyze` | `--profile-config` | `contextree analyze . --profile my-team --profile-config ./configs/contextree.yaml` | Carga perfiles desde YAML especifico. |
| `analyze` | `--ai explain` | `contextree analyze . --ai explain` | Agrega auditoria IA explicativa al analisis. |
| `analyze` | `--ai full` | `contextree analyze . --ai full` | Profundiza auditoria IA (sin alterar score base). |
| `analyze` | `--ai-strict` | `contextree analyze . --ai full --ai-strict` | Falla si no hay provider real, sin fallback a mock. |
| `analyze` | `--out` | `contextree analyze . --output md --out ./reports/analyze.md` | Guarda el resultado en archivo. |
| `docgen` | _(sin flags)_ | `contextree docgen .` | Genera documentacion compuesta (tree + analisis). |
| `docgen` | `--output md` | `contextree docgen . --output md --out ./docs/docgen.md` | Genera documentacion en Markdown. |
| `docgen` | `--output json --pretty` | `contextree docgen . --output json --pretty --out ./docs/docgen.json` | Exporta documentacion estructurada en JSON. |
| `docgen` | `--profile` | `contextree docgen . --profile hexagonal-strict` | Documenta usando reglas del perfil indicado. |
| `docgen` | `--profile-config` | `contextree docgen . --profile cliente-a --profile-config ./configs/cliente-a.yaml` | Usa YAML de perfiles del entorno cliente. |
| `docgen` | `--ai explain` | `contextree docgen . --ai explain` | Agrega narrativa IA explicativa al documento. |
| `docgen` | `--ai full` | `contextree docgen . --ai full` | Genera artefactos IA (README.ai.md y DOCX). |
| `docgen` | `--ai-readme` | `contextree docgen . --ai full --ai-readme ./docs/ARCHITECTURE.md` | Define salida Markdown IA personalizada. |
| `docgen` | `--ai-docx` | `contextree docgen . --ai full --ai-docx ./docs/ARCHITECTURE.docx` | Define salida DOCX IA general. |
| `docgen` | `--template` | `contextree docgen . --ai full --template ./docs/templates/architecture-template.docx` | Usa plantilla DOCX y rellena contenido por heading. |
| `docgen` | `--template-docx` | `contextree docgen . --ai full --template ./docs/templates/architecture-template.docx --template-docx ./docs/architecture-institucional.docx` | Define salida DOCX del flujo con plantilla. |
| `docgen` | `--template` (solo nombre) | `contextree docgen . --ai full --template architecture-template.docx` | Busca el archivo en el directorio actual de ejecucion. |
| `global` | `--output` invalido | `contextree analyze . --output xml` | Falla con error explicito por formato no soportado. |
| `global` | `--help` | `contextree docgen --help` | Muestra ayuda detallada del comando. |

---

## 🏗️ Arquitectura del Proyecto Mismo

Contextree **implementa arquitectura hexagonal** en su propia estructura:

```
internal/
├── domain/              # Núcleo: Node, Tree, tipos de negocio
├── application/         # Casos de uso: scan, analyze, docgen
│   ├── ai/              # Dominio IA (providers, retry, types)
│   ├── analyze/         # Lógica de análisis arquitectónico
│   ├── config/          # Manejo de configuración YAML
│   ├── docgen/          # Generación de documentación
│   └── scan/            # Escaneo de estructura
├── adapters/            # 🔌 Puertos de entrada/salida
│   ├── input/cli/       # Entrada: comandos Cobra
│   └── output/          # Salida: CLI, JSON, Markdown, DOCX
├── ports/               # Contratos (interfaces)
│   ├── input/clip/      # Puerto de entrada
│   └── output/          # Puertos de salida (renderer, filesystem, etc.)
└── shared/              # Utilidades compartidas
```

**Inversión de dependencias en acción:**
- La aplicación no sabe ni le importa si usa OpenAI, Gemini o un mock
- La CLI entra por un puerto, se transforma en casos de uso y sale por adapters
- Cambiar de provider IA = cambiar 2 líneas en YAML

---

## 🚀 Configuración para Producción/GitHub

### ✅ Información Sensible (Checklist)

Antes de subir a GitHub, verifica:

- [ ] **Sin claves API en código**: ✅ Contextree usa variables de entorno, no hardcodes
- [ ] **Sin `.env` en repositorio**: Agrega a `.gitignore`:
  ```gitignore
  .env
  .env.local
  *.env
  ```
- [ ] **Sin credenciales en configuración**: Los archivos YAML en `configs/` contienen solo nombres de variables, no valores
- [ ] **Variables de entorno documentadas**: Deja claro qué variables son necesarias (ver siguiente sección)

### 🔐 Configuración en Desarrollo

Para ejecutar Contextree localmente con IA:

```bash
# Opción 1: Variables de entorno en terminal
export GEMINI_API_KEY="tu-clave-aqui"
go run ./cmd/contextree analyze .

# Opción 2: PowerShell (Windows)
$env:GEMINI_API_KEY = "tu-clave-aqui"
go run ./cmd/contextree analyze .

# Opción 3: .env local (no commits)
# Crea .env.local (excluído en .gitignore)
# Luego cárgalo antes de ejecutar (tu responsabilidad)
```

**Variables requeridas** (según el provider configurado):

- `GEMINI_API_KEY`: Si usas `provider: gemini`
- `OPENAI_API_KEY`: Si usas `provider: openai`
- `GROQ_API_KEY`: Si usas `provider: groq`

Si no deseas usar IA durante desarrollo, ejecuta sin `--ai`:

```bash
contextree analyze . --ai off
```

---

## ⚠️ Estado Actual y Trabajo Pendiente

### ✅ Funcionalidades Estables

- Escaneo de estructura de proyectos (`scan`)
- Análisis de arquitectura con múltiples perfiles (`analyze`)
- Generación de documentación compuesta (`docgen`)
- Integración con múltiples providers IA
- Salida en CLI, JSON, Markdown y DOCX
- Configuración flexible con YAML personalizable

### 🔨 Trabajo en Progreso

- **Tests exhaustivos**: Solo hay validaciones básicas, faltan tests unitarios e integración
- **Cobertura de arquitecturas adicionales**: Actualmente optimizado para hexagonal y clean; expandir a otros patrones
- **Optimización de performance**: El análisis de dependencias podría ser más eficiente en proyectos muy grandes
- **Documentación técnica interna**: Comentarios de código y guía de contribución

### 📋 Ideas Futuras

- Generación de diagramas C4 automáticos
- Detección de code smells y anti-patrones
- Comparación de arquitectura en el tiempo (histórico)
- Plugin system para análisis personalizados
- Soporte para otros lenguajes (Python, TypeScript, Java)

---

## 🧠 Qué Puedes Aprender Estudiando Este Código

### Arquitectura Hexagonal en Go

- **Puertos como interfaces**: `ports/input/clip/cli.go`, `ports/output/renderer.go`
- **Adapters desacoplados**: Cada provider IA es un adapter intercambiable
- **Dominio independiente**: `internal/domain/` sin dependencias externas
- **Inversión de dependencias**: `application/` define interfaces, `adapters/` las implementa

### Patrones de Diseño

- **Factory Pattern**: `ai/provider_factory.go` crea providers sin conocer el tipo específico
- **Strategy Pattern**: Diferentes estrategias de análisis (`analyze/detector.go`)
- **Adapter Pattern**: Múltiples renderers (CLI, JSON, Markdown, DOCX)
- **Chain of Responsibility**: Encadenamiento de fallbacks en providers IA

### Go Específico

- Interfaces pequeñas y especializadas
- Manejo de errores con `fmt.Errorf` y stack traces
- Concurrencia y context (preparado para expansión)
- Parsing y AST para análisis de código (ver `astutils/`)
- YAML parsing con `yaml.v3`

---

## 📝 Cómo Contribuir

Este es un proyecto educativo, pero todo feedback es bienvenido:

1. **Forks y Pull Requests**: Siéntete libre de bifurcar y mejorar
2. **Issues**: Reporta bugs, sugiere features, haz preguntas
3. **Tests**: Si agregas funcionalidad, acompaña con tests
4. **Documentación**: Si algo no está claro, mejora los comentarios

---

## 📄 Licencia

Ver `LICENSE`.

---

## 🎓 Agradecimientos y Contexto

Contextree fue creado como un ejercicio de **aprendizaje profesional**, inspirado en necesidades reales de:

- Documentación técnica corporativa
- Validación de patrones arquitectónicos
- Automatización de reportes

Si este proyecto te resulta útil para entender arquitectura hexagonal o para automatizar tu documentación técnica, ¡excelente! Es exactamente lo que se buscaba lograr.
