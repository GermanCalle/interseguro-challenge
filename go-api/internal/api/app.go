// Package api wires the HTTP endpoints of the QR service.
package api

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/static"

	"interseguro-challenge/go-api/internal/auth"
	"interseguro-challenge/go-api/internal/qr"
)

const tokenTTL = time.Hour

// StatsComputer is the statistics API as seen from this service.
type StatsComputer interface {
	Compute(ctx context.Context, bearerToken string, matrices map[string][][]float64) (json.RawMessage, error)
}

type Config struct {
	JWTSecret    string
	DemoUser     string
	DemoPassword string
	Stats        StatsComputer
	// StaticDir, when set, is served at / (the optional frontend).
	StaticDir string
}

type handler struct{ cfg Config }

// New builds the app:
//
//	GET  /health          liveness, public
//	POST /api/auth/login  {username, password} -> {token, tokenType, expiresIn}
//	POST /api/qr          {matrix} -> {q, r, statistics}, requires Bearer token
func New(cfg Config) *fiber.App {
	h := &handler{cfg: cfg}
	app := fiber.New(fiber.Config{ErrorHandler: jsonErrorHandler})

	app.Get("/health", func(c fiber.Ctx) error {
		return c.JSON(fiber.Map{"status": "ok"})
	})
	app.Post("/api/auth/login", h.login)
	app.Post("/api/qr", h.requireToken, h.factorize)

	if cfg.StaticDir != "" {
		app.Get("/*", static.New(cfg.StaticDir))
	}
	return app
}

type loginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

func (h *handler) login(c fiber.Ctx) error {
	var req loginRequest
	if err := json.Unmarshal(c.Body(), &req); err != nil {
		return fail(c, fiber.StatusBadRequest, "body must be JSON with username and password")
	}
	userOK := subtle.ConstantTimeCompare([]byte(req.Username), []byte(h.cfg.DemoUser)) == 1
	passOK := subtle.ConstantTimeCompare([]byte(req.Password), []byte(h.cfg.DemoPassword)) == 1
	if !userOK || !passOK {
		return fail(c, fiber.StatusUnauthorized, "invalid credentials")
	}
	token, err := auth.IssueToken(h.cfg.JWTSecret, req.Username, tokenTTL)
	if err != nil {
		return err
	}
	return c.JSON(fiber.Map{
		"token":     token,
		"tokenType": "Bearer",
		"expiresIn": int(tokenTTL.Seconds()),
	})
}

func (h *handler) requireToken(c fiber.Ctx) error {
	token, found := strings.CutPrefix(c.Get(fiber.HeaderAuthorization), "Bearer ")
	if !found || auth.VerifyToken(h.cfg.JWTSecret, token) != nil {
		return fail(c, fiber.StatusUnauthorized, auth.ErrInvalidToken.Error())
	}
	c.Locals("token", token)
	return c.Next()
}

type qrRequest struct {
	Matrix [][]*float64 `json:"matrix"`
}

func (h *handler) factorize(c fiber.Ctx) error {
	matrix, err := parseMatrix(c.Body())
	if err != nil {
		return fail(c, fiber.StatusBadRequest, err.Error())
	}
	q, r, err := qr.Factorize(matrix)
	if err != nil {
		return fail(c, fiber.StatusBadRequest, err.Error())
	}

	token, _ := c.Locals("token").(string)
	statistics, err := h.cfg.Stats.Compute(c.Context(), token, map[string][][]float64{"q": q, "r": r})
	if err != nil {
		return fail(c, fiber.StatusBadGateway, "could not get statistics from the statistics API")
	}
	return c.JSON(fiber.Map{"q": q, "r": r, "statistics": statistics})
}

var errMatrixFormat = errors.New(`body must be {"matrix": [[number, ...], ...]}`)

// parseMatrix decodes through pointers so that null is rejected instead of
// silently becoming 0.
func parseMatrix(body []byte) ([][]float64, error) {
	var req qrRequest
	if err := json.Unmarshal(body, &req); err != nil {
		return nil, errMatrixFormat
	}
	matrix := make([][]float64, len(req.Matrix))
	for i, row := range req.Matrix {
		matrix[i] = make([]float64, len(row))
		for j, v := range row {
			if v == nil {
				return nil, errMatrixFormat
			}
			matrix[i][j] = *v
		}
	}
	return matrix, nil
}

func fail(c fiber.Ctx, status int, message string) error {
	return c.Status(status).JSON(fiber.Map{"error": message})
}

func jsonErrorHandler(c fiber.Ctx, err error) error {
	status := fiber.StatusInternalServerError
	message := "internal error"
	var fe *fiber.Error
	if errors.As(err, &fe) {
		status, message = fe.Code, fe.Message
	}
	return fail(c, status, message)
}
