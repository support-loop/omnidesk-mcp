package mcp_test

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/go-core-fx/fiberfx/validation"
	"github.com/go-core-fx/healthfx"
	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/adaptor"
	"github.com/support-loop/omnidesk-mcp/internal/mcpserver"
	mcphandler "github.com/support-loop/omnidesk-mcp/internal/server/handlers/mcp"
)

const (
	routePath       = "/api/v1/mcp"
	initializeRPC   = `{"jsonrpc":"2.0","id":%d,"method":"initialize","params":{"protocolVersion":"2025-11-25","capabilities":{},"clientInfo":{"name":"spike","version":"1"}}}`
	toolsListRPC    = `{"jsonrpc":"2.0","id":%d,"method":"tools/list","params":{}}`
	pingRPC         = `{"jsonrpc":"2.0","id":%d,"method":"ping"}`
	testTimeout     = 5 * time.Second
	delayedResponse = 2100 * time.Millisecond
)

type fiberResponse struct {
	status int
	header http.Header
	body   []byte
}

func testVersion() healthfx.Version {
	return healthfx.Version{
		Version:   "v9.8.7-test",
		ReleaseID: 42,
		BuildDate: "2026-12-09",
		GitCommit: "abcdef",
		GoVersion: "go1.26",
	}
}

func newApp() *fiber.App {
	app := fiber.New()
	v1 := app.Group("/api/v1")
	v1.Use(validation.Middleware)
	mcphandler.New(mcpserver.NewServer(testVersion(), nil, nil)).Register(v1)

	return app
}

func doRequest(app *fiber.App, method, path, body, host string) (fiberResponse, error) {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json, text/event-stream")
	if host != "" {
		req.Host = host
	}

	resp, err := app.Test(req, fiber.TestConfig{Timeout: testTimeout, FailOnTimeout: true})
	if err != nil {
		return fiberResponse{}, fmt.Errorf("app test: %w", err)
	}
	defer resp.Body.Close()

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return fiberResponse{}, fmt.Errorf("read body: %w", err)
	}

	return fiberResponse{status: resp.StatusCode, header: resp.Header, body: data}, nil
}

func request(t *testing.T, app *fiber.App, method, path, body, host string) fiberResponse {
	t.Helper()

	resp, err := doRequest(app, method, path, body, host)
	if err != nil {
		t.Fatalf("request: %v", err)
	}

	return resp
}

func decodeResult(t *testing.T, body []byte) map[string]json.RawMessage {
	t.Helper()

	var envelope struct {
		Result map[string]json.RawMessage `json:"result"`
		Error  json.RawMessage            `json:"error"`
	}
	if err := json.Unmarshal(body, &envelope); err != nil {
		t.Fatalf("decode %q: %v", body, err)
	}
	if len(envelope.Error) > 0 && string(envelope.Error) != "null" {
		t.Fatalf("rpc error: %s", envelope.Error)
	}

	return envelope.Result
}

func requireOKJSON(t *testing.T, resp fiberResponse) {
	t.Helper()

	if resp.status != http.StatusOK {
		t.Fatalf("status = %d, body = %s", resp.status, resp.body)
	}
	if ct := resp.header.Get("Content-Type"); !strings.HasPrefix(ct, "application/json") {
		t.Fatalf("content-type = %q, want application/json", ct)
	}
	if len(resp.body) == 0 || resp.body[0] != '{' {
		t.Fatalf("body is not plain JSON: %q", resp.body)
	}
}

func TestFiberRouteProtocol(t *testing.T) {
	t.Parallel()

	app := newApp()
	initResp := request(
		t,
		app,
		http.MethodPost,
		routePath,
		`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-11-25","capabilities":{},"clientInfo":{"name":"spike","version":"1"}}}`,
		"127.0.0.1:3000",
	)
	requireOKJSON(t, initResp)

	initResult := decodeResult(t, initResp.body)
	var serverInfo struct {
		Name    string `json:"name"`
		Version string `json:"version"`
	}
	if err := json.Unmarshal(initResult["serverInfo"], &serverInfo); err != nil {
		t.Fatalf("serverInfo: %v", err)
	}
	if serverInfo.Name == "" || serverInfo.Version == "" {
		t.Fatalf("serverInfo = %+v", serverInfo)
	}
	if serverInfo.Version != testVersion().Version {
		t.Fatalf("serverInfo.version = %q, want %q", serverInfo.Version, testVersion().Version)
	}

	listResp := request(t, app, http.MethodPost, routePath,
		`{"jsonrpc":"2.0","id":2,"method":"tools/list","params":{}}`, "127.0.0.1:3000")
	requireOKJSON(t, listResp)

	var tools []json.RawMessage
	if err := json.Unmarshal(decodeResult(t, listResp.body)["tools"], &tools); err != nil {
		t.Fatalf("tools: %v", err)
	}
	if len(tools) != 0 {
		t.Fatalf("tools/list returned %d tools, want 0", len(tools))
	}

	pingResp := request(t, app, http.MethodPost, routePath,
		`{"jsonrpc":"2.0","id":3,"method":"ping"}`, "127.0.0.1:3000")
	requireOKJSON(t, pingResp)
	_ = decodeResult(t, pingResp.body)
}

func TestFiberRouteGetIsMethodNotAllowed(t *testing.T) {
	t.Parallel()

	app := newApp()
	resp := request(t, app, http.MethodGet, routePath, "", "127.0.0.1:3000")
	if resp.status != http.StatusMethodNotAllowed {
		t.Fatalf("GET status = %d, want 405; body = %s", resp.status, resp.body)
	}
	if allow := resp.header.Get("Allow"); allow != "POST" {
		t.Fatalf("GET Allow = %q, want POST", allow)
	}
}

func TestValidationMiddlewarePassesBodyUnmodified(t *testing.T) {
	t.Parallel()

	const body = `{"jsonrpc":"2.0","id":42,"method":"initialize","params":{"probe":true}}`
	seen := make(chan string, 1)
	app := fiber.New()
	v1 := app.Group("/api/v1")
	v1.Use(validation.Middleware)
	v1.Post("/echo", adaptor.HTTPHandler(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		data, err := io.ReadAll(r.Body)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		seen <- string(data)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(data)
	})))

	resp := request(t, app, http.MethodPost, "/api/v1/echo", body, "127.0.0.1:3000")
	if resp.status != http.StatusOK {
		t.Fatalf("echo status = %d, body = %s", resp.status, resp.body)
	}
	if got := string(resp.body); got != body {
		t.Fatalf("echo body = %q, want %q", got, body)
	}
	if got := <-seen; got != body {
		t.Fatalf("handler saw %q, want %q", got, body)
	}
}

func TestFiberConcurrentClients(t *testing.T) {
	t.Parallel()

	app := newApp()
	const clients = 2
	var wg sync.WaitGroup
	errs := make(chan error, clients)
	for i := range clients {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			initResp, err := doRequest(
				app,
				http.MethodPost,
				routePath,
				`{"jsonrpc":"2.0","id":`+strconv.Itoa(
					100+id,
				)+`,"method":"initialize","params":{"protocolVersion":"2025-11-25","capabilities":{},"clientInfo":{"name":"spike","version":"1"}}}`,
				"127.0.0.1:3000",
			)
			if err != nil {
				errs <- err
				return
			}
			if initResp.status != http.StatusOK {
				errs <- fmt.Errorf("client %d initialize status %d: %s", id, initResp.status, initResp.body)
				return
			}
			listResp, err := doRequest(app, http.MethodPost, routePath,
				`{"jsonrpc":"2.0","id":`+strconv.Itoa(200+id)+`,"method":"tools/list","params":{}}`,
				"127.0.0.1:3000")
			if err != nil {
				errs <- err
				return
			}
			if listResp.status != http.StatusOK {
				errs <- fmt.Errorf("client %d tools/list status %d: %s", id, listResp.status, listResp.body)
				return
			}
			if !json.Valid(listResp.body) {
				errs <- fmt.Errorf("client %d tools/list body is not JSON: %s", id, listResp.body)
			}
		}(i)
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Error(err)
	}
}

func TestFiberDelayedResponseSurvives(t *testing.T) {
	t.Parallel()

	base := mcpserver.NewHandler(mcpserver.NewServer(testVersion(), nil, nil))
	slow := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(delayedResponse)
		base.ServeHTTP(w, r)
	})
	app := fiber.New()
	v1 := app.Group("/api/v1")
	v1.Use(validation.Middleware)
	v1.Post("/mcp", adaptor.HTTPHandler(slow))

	start := time.Now()
	resp := request(
		t,
		app,
		http.MethodPost,
		routePath,
		`{"jsonrpc":"2.0","id":9,"method":"initialize","params":{"protocolVersion":"2025-11-25","capabilities":{},"clientInfo":{"name":"spike","version":"1"}}}`,
		"127.0.0.1:3000",
	)
	if elapsed := time.Since(start); elapsed < delayedResponse {
		t.Fatalf("elapsed %s < delay %s", elapsed, delayedResponse)
	}
	requireOKJSON(t, resp)
	_ = decodeResult(t, resp.body)
}

func TestFiberAdaptorLocalAddrProtection(t *testing.T) {
	t.Parallel()

	resp := request(
		t,
		newApp(),
		http.MethodPost,
		routePath,
		`{"jsonrpc":"2.0","id":7,"method":"initialize","params":{"protocolVersion":"2025-11-25","capabilities":{},"clientInfo":{"name":"spike","version":"1"}}}`,
		"evil.example",
	)
	t.Logf("non-loopback Host through fasthttpadaptor: status=%d", resp.status)
	if resp.status != http.StatusOK {
		t.Fatalf("status = %d, want 200; body = %s", resp.status, resp.body)
	}
}
