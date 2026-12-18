package api

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/golang-jwt/jwt/v5"

	"interseguro-challenge/go-api/internal/auth"
	"interseguro-challenge/go-api/internal/stats"
)

const (
	testSecret   = "test-secret"
	testUser     = "tester"
	testPassword = "s3cret"
)

type fakeStatsAPI struct {
	server       *httptest.Server
	receivedPath string
	receivedAuth string
	receivedBody map[string]map[string][][]float64
	responseCode int
	responseBody string
}

func newFakeStatsAPI(t *testing.T) *fakeStatsAPI {
	f := &fakeStatsAPI{responseCode: http.StatusOK, responseBody: `{"max":5,"min":0,"average":1.5,"sum":9,"isAnyDiagonal":false}`}
	f.server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		f.receivedPath = r.URL.Path
		f.receivedAuth = r.Header.Get("Authorization")
		body, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(body, &f.receivedBody)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(f.responseCode)
		_, _ = w.Write([]byte(f.responseBody))
	}))
	t.Cleanup(f.server.Close)
	return f
}

func newTestApp(statsURL string) *fiber.App {
	return New(Config{
		JWTSecret:    testSecret,
		DemoUser:     testUser,
		DemoPassword: testPassword,
		Stats:        stats.NewClient(statsURL, 2*time.Second),
	})
}

func send(t *testing.T, app *fiber.App, method, path, token, body string) (int, map[string]any) {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := app.Test(req, fiber.TestConfig{Timeout: 5 * time.Second})
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	defer resp.Body.Close()
	var decoded map[string]any
	raw, _ := io.ReadAll(resp.Body)
	_ = json.Unmarshal(raw, &decoded)
	return resp.StatusCode, decoded
}

func validToken(t *testing.T) string {
	t.Helper()
	token, err := auth.IssueToken(testSecret, testUser, time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	return token
}

func TestCA1_QREndpointReturnsFactorization(t *testing.T) {
	fake := newFakeStatsAPI(t)
	app := newTestApp(fake.server.URL)

	status, body := send(t, app, http.MethodPost, "/api/qr", validToken(t), `{"matrix":[[3],[4]]}`)

	if status != http.StatusOK {
		t.Fatalf("status = %d, body = %v", status, body)
	}
	assertJSONMatrix(t, body["q"], [][]float64{{0.6, -0.8}, {0.8, 0.6}})
	assertJSONMatrix(t, body["r"], [][]float64{{5}, {0}})
}

func TestCA2_SendsQAndRToStatsAPIOverHTTP(t *testing.T) {
	fake := newFakeStatsAPI(t)
	app := newTestApp(fake.server.URL)
	token := validToken(t)

	status, body := send(t, app, http.MethodPost, "/api/qr", token, `{"matrix":[[3],[4]]}`)

	if status != http.StatusOK {
		t.Fatalf("status = %d, body = %v", status, body)
	}
	if fake.receivedPath != "/api/stats" {
		t.Fatalf("stats API called at %q, want /api/stats", fake.receivedPath)
	}
	if fake.receivedAuth != "Bearer "+token {
		t.Fatalf("stats API got Authorization %q, want the caller's token", fake.receivedAuth)
	}
	sent := fake.receivedBody["matrices"]
	assertMatrix(t, "sent q", sent["q"], [][]float64{{0.6, -0.8}, {0.8, 0.6}})
	assertMatrix(t, "sent r", sent["r"], [][]float64{{5}, {0}})
	statistics, ok := body["statistics"].(map[string]any)
	if !ok || statistics["sum"] != 9.0 {
		t.Fatalf("statistics = %v, want the stats API response", body["statistics"])
	}
}

func TestCA2_StatsAPIErrorReturnsBadGateway(t *testing.T) {
	fake := newFakeStatsAPI(t)
	fake.responseCode = http.StatusInternalServerError
	fake.responseBody = `{"error":"boom"}`
	app := newTestApp(fake.server.URL)

	status, body := send(t, app, http.MethodPost, "/api/qr", validToken(t), `{"matrix":[[1,2],[3,4]]}`)

	if status != http.StatusBadGateway || body["error"] == nil {
		t.Fatalf("status = %d, body = %v, want 502 with error", status, body)
	}
}

func TestCA2_StatsAPIUnreachableReturnsBadGateway(t *testing.T) {
	fake := newFakeStatsAPI(t)
	fake.server.Close()
	app := newTestApp(fake.server.URL)

	status, body := send(t, app, http.MethodPost, "/api/qr", validToken(t), `{"matrix":[[1,2],[3,4]]}`)

	if status != http.StatusBadGateway || body["error"] == nil {
		t.Fatalf("status = %d, body = %v, want 502 with error", status, body)
	}
}

func TestCA6_LoginIssuesUsableToken(t *testing.T) {
	fake := newFakeStatsAPI(t)
	app := newTestApp(fake.server.URL)

	status, body := send(t, app, http.MethodPost, "/api/auth/login", "",
		`{"username":"tester","password":"s3cret"}`)

	if status != http.StatusOK {
		t.Fatalf("login status = %d, body = %v", status, body)
	}
	token, _ := body["token"].(string)
	if token == "" || body["tokenType"] != "Bearer" || body["expiresIn"] != 3600.0 {
		t.Fatalf("unexpected login body %v", body)
	}
	status, _ = send(t, app, http.MethodPost, "/api/qr", token, `{"matrix":[[1]]}`)
	if status != http.StatusOK {
		t.Fatalf("token from login rejected with %d", status)
	}
}

func TestCA6_LoginRejectsBadCredentials(t *testing.T) {
	app := newTestApp("http://unused")
	cases := map[string]string{
		"wrong password": `{"username":"tester","password":"nope"}`,
		"wrong user":     `{"username":"other","password":"s3cret"}`,
		"empty body":     `{}`,
	}
	for name, body := range cases {
		t.Run(name, func(t *testing.T) {
			status, resp := send(t, app, http.MethodPost, "/api/auth/login", "", body)
			if status != http.StatusUnauthorized || resp["error"] == nil {
				t.Fatalf("status = %d, body = %v, want 401", status, resp)
			}
		})
	}
}

func TestCA6_QREndpointRequiresValidToken(t *testing.T) {
	fake := newFakeStatsAPI(t)
	app := newTestApp(fake.server.URL)
	expired, _ := auth.IssueToken(testSecret, testUser, -time.Minute)
	otherSecret, _ := auth.IssueToken("another-secret", testUser, time.Hour)
	noneAlg, _ := jwt.NewWithClaims(jwt.SigningMethodNone, jwt.MapClaims{
		"sub": testUser, "exp": time.Now().Add(time.Hour).Unix(),
	}).SignedString(jwt.UnsafeAllowNoneSignatureType)

	cases := map[string]string{
		"missing token":        "",
		"malformed token":      "not-a-jwt",
		"expired token":        expired,
		"wrong signing secret": otherSecret,
		"unsigned token":       noneAlg,
	}
	for name, token := range cases {
		t.Run(name, func(t *testing.T) {
			status, body := send(t, app, http.MethodPost, "/api/qr", token, `{"matrix":[[1]]}`)
			if status != http.StatusUnauthorized || body["error"] == nil {
				t.Fatalf("status = %d, body = %v, want 401", status, body)
			}
		})
	}
	if fake.receivedPath != "" {
		t.Fatal("stats API must not be called for unauthorized requests")
	}
}

func TestHealthIsPublic(t *testing.T) {
	app := newTestApp("http://unused")
	status, body := send(t, app, http.MethodGet, "/health", "", "")
	if status != http.StatusOK || body["status"] != "ok" {
		t.Fatalf("status = %d, body = %v", status, body)
	}
}

func TestCA7_InvalidMatrixReturnsBadRequest(t *testing.T) {
	fake := newFakeStatsAPI(t)
	app := newTestApp(fake.server.URL)
	token := validToken(t)
	tooLarge := `{"matrix":[[` + strings.Repeat("1,", 100) + `1]]}`

	cases := map[string]string{
		"malformed JSON":     `{"matrix":[[1,2]`,
		"missing matrix":     `{}`,
		"empty matrix":       `{"matrix":[]}`,
		"empty row":          `{"matrix":[[]]}`,
		"ragged rows":        `{"matrix":[[1,2],[3]]}`,
		"string value":       `{"matrix":[[1,"2"]]}`,
		"null value":         `{"matrix":[[1,null]]}`,
		"not an array":       `{"matrix":5}`,
		"flat array":         `{"matrix":[1,2,3]}`,
		"more than 100 cols": tooLarge,
	}
	for name, body := range cases {
		t.Run(name, func(t *testing.T) {
			status, resp := send(t, app, http.MethodPost, "/api/qr", token, body)
			msg, _ := resp["error"].(string)
			if status != http.StatusBadRequest || msg == "" {
				t.Fatalf("status = %d, body = %v, want 400 with message", status, resp)
			}
		})
	}
	if fake.receivedPath != "" {
		t.Fatal("stats API must not be called for invalid input")
	}
}

func assertJSONMatrix(t *testing.T, got any, want [][]float64) {
	t.Helper()
	raw, _ := json.Marshal(got)
	var m [][]float64
	if err := json.Unmarshal(raw, &m); err != nil {
		t.Fatalf("not a matrix: %v", got)
	}
	assertMatrix(t, "matrix", m, want)
}

func assertMatrix(t *testing.T, label string, got, want [][]float64) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("%s has %d rows, want %d", label, len(got), len(want))
	}
	for i := range want {
		for j := range want[i] {
			if d := got[i][j] - want[i][j]; d > 1e-9 || d < -1e-9 {
				t.Fatalf("%s[%d][%d] = %v, want %v", label, i, j, got[i][j], want[i][j])
			}
		}
	}
}

func TestCA10_ServesFrontendWhenConfigured(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "index.html"), []byte("<h1>QR</h1>"), 0o600); err != nil {
		t.Fatal(err)
	}
	app := New(Config{JWTSecret: testSecret, StaticDir: dir, Stats: stats.NewClient("http://unused", time.Second)})

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK || !strings.Contains(string(body), "<h1>QR</h1>") {
		t.Fatalf("status = %d, body = %q", resp.StatusCode, body)
	}
}
