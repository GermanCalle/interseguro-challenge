# Reto técnico Interseguro: factorización QR y estadísticas

Dos APIs REST que trabajan en cadena:

- **qr-api** (Go 1.27 + Fiber v3) recibe una matriz rectangular, calcula su factorización QR y envía Q y R por HTTP a la segunda API.
- **stats-api** (Node.js 26 + Express 5) recibe las matrices y calcula el máximo, el mínimo, el promedio, la suma total y si alguna es diagonal.

Las dos están protegidas con JWT, se distribuyen como imágenes Docker y tienen tests unitarios, de integración y de punta a punta. La API en Go además sirve un frontend que permite probar todo desde el navegador.

## Arquitectura

```mermaid
flowchart LR
    U[Navegador / cliente] -- "POST /api/auth/login" --> G
    U -- "POST /api/qr + Bearer JWT" --> G[qr-api<br/>Go + Fiber]
    G -- "POST /api/stats + mismo JWT" --> N[stats-api<br/>Node + Express]
    N -- "estadísticas" --> G
    G -- "{q, r, statistics}" --> U
```

1. El cliente obtiene un token en `POST /api/auth/login`.
2. Envía la matriz a `POST /api/qr` con `Authorization: Bearer <token>`.
3. qr-api valida la matriz, calcula Q y R y llama a stats-api reenviando el mismo token.
4. qr-api responde con Q, R y las estadísticas en una sola respuesta.

stats-api también se puede llamar directamente, con el mismo token.

## Endpoints

### qr-api (puerto 8080)

| Método | Ruta | Auth | Descripción |
|---|---|---|---|
| GET | `/health` | No | Estado del servicio |
| POST | `/api/auth/login` | No | `{username, password}` → `{token, tokenType, expiresIn}` |
| POST | `/api/qr` | JWT | `{matrix: number[][]}` → `{q, r, statistics}` |
| GET | `/` | No | Frontend |

### stats-api (puerto 3000)

| Método | Ruta | Auth | Descripción |
|---|---|---|---|
| GET | `/health` | No | Estado del servicio |
| POST | `/api/stats` | JWT | `{matrices: {nombre: number[][]}}` → estadísticas |

### Ejemplo

```bash
TOKEN=$(curl -s localhost:8080/api/auth/login \
  -H 'Content-Type: application/json' \
  -d '{"username":"interseguro","password":"change-me"}' | jq -r .token)

curl -s localhost:8080/api/qr \
  -H "Authorization: Bearer $TOKEN" -H 'Content-Type: application/json' \
  -d '{"matrix":[[12,-51,4],[6,167,-68],[-4,24,-41]]}' | jq
```

Respuesta real:

```json
{
  "q": [[0.8571428571428572, -0.39428571428571424, -0.3314285714285714],
        [0.4285714285714286, 0.9028571428571428, 0.03428571428571427],
        [-0.28571428571428575, 0.1714285714285714, -0.9428571428571427]],
  "r": [[14, 21.000000000000007, -14.000000000000004], [0, 175, -70], [0, 0, 35]],
  "statistics": {
    "max": 175, "min": -70, "average": 8.96888888888889, "sum": 161.44,
    "isAnyDiagonal": false,
    "perMatrix": {
      "q": {"max": 0.9028571428571428, "min": -0.9428571428571427, "average": 0.04888888888888892, "sum": 0.4400000000000003, "isDiagonal": false},
      "r": {"max": 175, "min": -70, "average": 17.88888888888889, "sum": 161, "isDiagonal": false}
    }
  }
}
```

El `21.000000000000007` de R es redondeo normal de punto flotante: solo se limpian a 0 los valores cercanos a cero.

Los errores siempre tienen la forma `{"error": "mensaje"}`: 400 para una entrada inválida, 401 para un token ausente, inválido o vencido, y 502 si stats-api no responde.

## Cómo correrlo en local

Requisitos: Docker con Compose v2. Para los tests fuera de Docker: Go 1.27 y Node.js 26.

```bash
cp .env.example .env              # cambia JWT_SECRET y DEMO_PASSWORD
docker compose up -d --build
```

- Frontend: http://localhost:8080
- qr-api: http://localhost:8080/api/qr
- stats-api: http://localhost:3000/api/stats

Variables de entorno:

| Variable | Servicio | Uso |
|---|---|---|
| `JWT_SECRET` | ambos | Secreto HS256 compartido para firmar y validar tokens |
| `DEMO_USER`, `DEMO_PASSWORD` | qr-api | Credenciales del usuario de prueba |
| `STATS_API_URL` | qr-api | URL base de stats-api (`http://stats-api:3000` en Compose) |
| `PORT` | ambos | Puerto de escucha (por defecto 8080 y 3000) |
| `STATIC_DIR` | qr-api | Carpeta del frontend (`/public` en la imagen) |

## Tests

```bash
cd go-api && go test ./...        # unitarios + integración de qr-api
cd node-api && npm test           # unitarios + integración de stats-api
./scripts/e2e.sh                  # levanta Compose y prueba el flujo completo
```

- **Unitarios:** la QR en Go (`internal/qr`) y las estadísticas y la revisión de diagonal en Node (`statistics`, `diagonal`).
- **Integración por API:** qr-api con `app.Test` de Fiber y un stats-api falso con `httptest`, que verifica qué se envía por HTTP. stats-api con Supertest.
- **Punta a punta:** `e2e/e2e.test.mjs` usa `node:test` sin dependencias y corre contra los contenedores reales. Se configura con `QR_API_URL`, `STATS_API_URL`, `DEMO_USER` y `DEMO_PASSWORD`, así que sirve igual contra el despliegue en la nube.

Cada test lleva en el nombre el criterio de aceptación (CA) que cubre:

| CA | Criterio del reto | Unitario | Integración | Punta a punta |
|---|---|---|---|---|
| CA1 | Go recibe un array de arrays rectangular y devuelve su QR | `qr_test.go` | `TestCA1_QREndpointReturnsFactorization` | ✔ |
| CA2 | Go envía el resultado a Node por HTTP | — | `TestCA2_*` (cuerpo, token, errores 502) | ✔ |
| CA3 | Máximo, mínimo, promedio y suma total | `statistics.test.js` | `app.test.js` | ✔ |
| CA4 | Verificar si alguna matriz es diagonal | `diagonal.test.js`, `statistics.test.js` | `app.test.js` | ✔ |
| CA5 | Lógica correcta y eficiente | `TestCA5_RandomMatricesUpToMaxSize` (hasta 100×100) | — | — |
| CA6 | JWT protege las APIs (opcional) | — | `TestCA6_*`, `app.test.js` | ✔ |
| CA7 | Entradas inválidas → 400 con mensaje | `TestCA7_InvalidInput` | `TestCA7_*`, `app.test.js` | ✔ |
| CA8 | Docker + comunicación HTTP real | — | — | ✔ (`scripts/e2e.sh`) |
| CA9 | Despliegue en la nube | — | — | ✔ (contra Cloud Run) |
| CA10 | Frontend que consume las APIs (opcional) | — | `TestCA10_ServesFrontendWhenConfigured` | ✔ |

## Decisiones técnicas

- **QR con rotaciones de Givens.** El enunciado habla a la vez de "factorización QR" y de "rotación de la matriz". Givens resuelve las dos lecturas: la QR se obtiene aplicando rotaciones planas que anulan uno a uno los elementos bajo la diagonal. Es numéricamente estable y fácil de verificar. La alternativa habitual, Householder, usa reflexiones en vez de rotaciones y es algo más rápida en matrices densas grandes. Para el tamaño máximo permitido la diferencia no se nota.
- **QR completa.** Q es m×m y R es m×n, así que acepta matrices altas, cuadradas y anchas. La forma reducida perdería la base completa de Q.
- **Diagonal de R no negativa.** Si una entrada de la diagonal sale negativa, se invierte el signo de esa fila de R y de la columna de Q. Con eso la factorización es única para matrices de rango completo y el resultado es reproducible.
- **Tolerancias numéricas.** Los valores con |x| < 1e-12 se devuelven como 0, para no mostrar ruido de punto flotante como `-3.5e-17`. Una matriz se considera diagonal si todo valor fuera de i = j cumple |x| < 1e-10.
- **Matrices rectangulares diagonales.** "Diagonal" se interpreta como "todo valor fuera de la diagonal principal es 0", así que aplica también a matrices no cuadradas como R.
- **Estadísticas.** Se calculan sobre todos los valores de Q y R juntas, como pide el enunciado, y además por matriz en `perMatrix`. stats-api acepta cualquier conjunto de matrices con nombre, no solo `q` y `r`.
- **Límite de 100×100.** Givens es O(m²·n), así que el límite evita que una sola petición acapare el servicio.
- **Validación en las dos APIs.** stats-api es pública por su cuenta, así que no confía en lo que le mande qr-api. En Go el JSON se decodifica con punteros para rechazar `null`, que de otra forma se convertiría en 0 sin avisar.
- **JWT HS256 con secreto compartido.** qr-api emite el token y las dos APIs lo validan. qr-api lo reenvía a stats-api, así la llamada interna también va autenticada sin un segundo mecanismo. Solo se acepta HS256, con `exp` obligatorio, lo que rechaza tokens `alg: none`. Para producción usaría RS256: solo el emisor tendría la clave privada y los servicios validarían con la pública.
- **Errores de la API vecina → 502.** Si stats-api falla o no responde dentro del timeout (15 s, pensando en arranques en frío en la nube), qr-api responde 502 con un mensaje claro, no un 500 genérico.
- **Docker.** La imagen de Go es multi-stage sobre distroless `nonroot` y pesa unos 15 MB, sin shell ni compilador. La de Node instala solo dependencias de producción y corre como el usuario `node`.
- **Frontend servido por qr-api.** Al ser el mismo origen no hace falta CORS. Las estadísticas que muestra las calcula stats-api y llegan dentro de la respuesta de qr-api.

## Estructura

```
go-api/
  main.go                 configuración por variables de entorno
  internal/qr/            factorización QR (Givens) y validación
  internal/api/           endpoints Fiber, login y middleware JWT
  internal/auth/          emisión y verificación de tokens
  internal/stats/         cliente HTTP de stats-api
  public/index.html       frontend
node-api/
  src/app.js              endpoints Express
  src/statistics.js       estadísticas
  src/diagonal.js         revisión de diagonal
  src/validation.js       validación de la entrada
  src/auth.js             middleware JWT
e2e/                      tests de punta a punta
scripts/e2e.sh            levanta Compose y corre los tests de punta a punta
deploy/deploy.sh          despliegue a Cloud Run
```

## Despliegue en Google Cloud Run

| Servicio | URL |
|---|---|
| Frontend + qr-api | https://qr-api-163748908792.us-central1.run.app |
| stats-api | https://stats-api-163748908792.us-central1.run.app |

- Un servicio de Cloud Run por API, en `us-central1`. qr-api llama a stats-api por su URL HTTPS (`STATS_API_URL`).
- Cloud Build construye las imágenes a partir de los mismos Dockerfiles que se usan en local y las guarda en Artifact Registry.
- `min-instances=0` y `max-instances=1`: sin tráfico no hay instancias corriendo, y no puede escalar por encima de una. La primera petición después de un rato sin uso tarda unos segundos (arranque en frío); por eso el timeout de qr-api hacia stats-api es de 15 s.
- `JWT_SECRET`, `DEMO_USER` y `DEMO_PASSWORD` se pasan como variables de entorno del servicio desde un `.env` que no se versiona. En producción irían en Secret Manager.

Para desplegar de nuevo, con un proyecto de GCP activo en `gcloud` y las APIs de Cloud Run, Artifact Registry y Cloud Build habilitadas:

```bash
./deploy/deploy.sh
```

Los tests de punta a punta corren igual contra la nube:

```bash
set -a; source .env; set +a
QR_API_URL=https://qr-api-163748908792.us-central1.run.app \
STATS_API_URL=https://stats-api-163748908792.us-central1.run.app \
node --test e2e/*.test.mjs
```
