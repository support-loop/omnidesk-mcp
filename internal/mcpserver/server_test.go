package mcpserver_test

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/go-core-fx/healthfx"
	"github.com/support-loop/omnidesk-mcp/internal/mcpserver"
)

type rpcEnvelope struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id"`
	Result  json.RawMessage `json:"result"`
	Error   json.RawMessage `json:"error"`
}

type rpcCall struct {
	status int
	header http.Header
	body   []byte
}

func call(t *testing.T, method, url, body string, host string) rpcCall {
	t.Helper()

	req, err := http.NewRequestWithContext(context.Background(), method, url, strings.NewReader(body))
	if err != nil {
		t.Fatalf("new request: %v", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json, text/event-stream")
	if host != "" {
		req.Host = host
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("do request: %v", err)
	}
	defer resp.Body.Close()

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("read body: %v", err)
	}

	return rpcCall{status: resp.StatusCode, header: resp.Header, body: data}
}

func decode(t *testing.T, c rpcCall) rpcEnvelope {
	t.Helper()

	var env rpcEnvelope
	if err := json.Unmarshal(c.body, &env); err != nil {
		t.Fatalf("decode %q: %v", c.body, err)
	}
	return env
}

func initializeBody(id int) string {
	return `{"jsonrpc":"2.0","id":` + itoa(id) +
		`,"method":"initialize","params":{"protocolVersion":"2025-11-25","capabilities":{},` +
		`"clientInfo":{"name":"spike","version":"1"}}}`
}

func itoa(v int) string {
	if v == 0 {
		return "0"
	}
	var buf [20]byte
	i := len(buf)
	for v > 0 {
		i--
		buf[i] = byte('0' + v%10)
		v /= 10
	}
	return string(buf[i:])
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

func TestImplementationUsesSuppliedVersion(t *testing.T) {
	t.Parallel()

	version := testVersion()
	srv := httptest.NewServer(mcpserver.NewHandler(mcpserver.NewServer(version, nil, nil)))
	defer srv.Close()

	init := call(t, http.MethodPost, srv.URL, initializeBody(11), "")
	if init.status != http.StatusOK {
		t.Fatalf("initialize status = %d, body = %s", init.status, init.body)
	}
	var info struct {
		Result struct {
			ServerInfo struct {
				Name    string `json:"name"`
				Version string `json:"version"`
			} `json:"serverInfo"`
		} `json:"result"`
	}
	if err := json.Unmarshal(init.body, &info); err != nil {
		t.Fatalf("initialize unmarshal: %v", err)
	}
	if info.Result.ServerInfo.Version != version.Version {
		t.Fatalf("serverInfo.version = %q, want %q", info.Result.ServerInfo.Version, version.Version)
	}
	if info.Result.ServerInfo.Name == "" {
		t.Fatal("serverInfo.name is empty")
	}
}

func TestNetHTTPStreamableHTTP(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(mcpserver.NewHandler(mcpserver.NewServer(testVersion(), nil, nil)))
	defer srv.Close()

	init := call(t, http.MethodPost, srv.URL, initializeBody(1), "")
	if init.status != http.StatusOK {
		t.Fatalf("initialize status = %d, body = %s", init.status, init.body)
	}
	if ct := init.header.Get("Content-Type"); !strings.HasPrefix(ct, "application/json") {
		t.Fatalf("initialize content-type = %q, want application/json", ct)
	}
	if len(init.body) == 0 || init.body[0] != '{' {
		t.Fatalf("initialize body is not plain JSON: %q", init.body)
	}
	var info struct {
		Result struct {
			ServerInfo struct {
				Name    string `json:"name"`
				Version string `json:"version"`
			} `json:"serverInfo"`
		} `json:"result"`
	}
	if err := json.Unmarshal(init.body, &info); err != nil {
		t.Fatalf("initialize unmarshal: %v", err)
	}
	if info.Result.ServerInfo.Name == "" || info.Result.ServerInfo.Version == "" {
		t.Fatalf("initialize serverInfo = %+v", info.Result.ServerInfo)
	}

	list := call(t, http.MethodPost, srv.URL,
		`{"jsonrpc":"2.0","id":2,"method":"tools/list","params":{}}`, "")
	if list.status != http.StatusOK {
		t.Fatalf("tools/list status = %d, body = %s", list.status, list.body)
	}
	var tools struct {
		Result struct {
			Tools []json.RawMessage `json:"tools"`
		} `json:"result"`
	}
	if err := json.Unmarshal(list.body, &tools); err != nil {
		t.Fatalf("tools/list unmarshal: %v", err)
	}
	if len(tools.Result.Tools) != 0 {
		t.Fatalf("tools/list returned %d tools, want 0", len(tools.Result.Tools))
	}

	ping := call(t, http.MethodPost, srv.URL, `{"jsonrpc":"2.0","id":3,"method":"ping"}`, "")
	if ping.status != http.StatusOK || len(decode(t, ping).Error) != 0 {
		t.Fatalf("ping status = %d, body = %s", ping.status, ping.body)
	}

	get := call(t, http.MethodGet, srv.URL, "", "")
	if get.status != http.StatusMethodNotAllowed {
		t.Fatalf("GET status = %d, want 405", get.status)
	}
	if allow := get.header.Get("Allow"); allow != "POST" {
		t.Fatalf("GET Allow = %q, want POST", allow)
	}
}

func TestConcurrentClients(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(mcpserver.NewHandler(mcpserver.NewServer(testVersion(), nil, nil)))
	defer srv.Close()

	const clients = 2
	var wg sync.WaitGroup
	errs := make(chan error, clients)
	for i := range clients {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			init := call(t, http.MethodPost, srv.URL, initializeBody(100+id), "")
			if init.status != http.StatusOK {
				errs <- fmt.Errorf("client %d initialize status %d", id, init.status)
				return
			}
			list := call(t, http.MethodPost, srv.URL,
				`{"jsonrpc":"2.0","id":`+itoa(200+id)+`,"method":"tools/list","params":{}}`, "")
			if list.status != http.StatusOK {
				errs <- fmt.Errorf("client %d tools/list status %d", id, list.status)
				return
			}
			var result rpcEnvelope
			if err := json.Unmarshal(list.body, &result); err != nil {
				errs <- err
			}
		}(i)
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Error(err)
	}
}

func TestDelayedResponseSurvives(t *testing.T) {
	t.Parallel()

	const delay = 2100 * time.Millisecond
	base := mcpserver.NewHandler(mcpserver.NewServer(testVersion(), nil, nil))
	slow := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(delay)
		base.ServeHTTP(w, r)
	})
	srv := httptest.NewServer(slow)
	defer srv.Close()

	start := time.Now()
	resp := call(t, http.MethodPost, srv.URL, initializeBody(9), "")
	elapsed := time.Since(start)

	if elapsed < delay {
		t.Fatalf("elapsed %s < delay %s", elapsed, delay)
	}
	if resp.status != http.StatusOK {
		t.Fatalf("delayed status = %d, body = %s", resp.status, resp.body)
	}
	if len(decode(t, resp).Error) != 0 {
		t.Fatalf("delayed rpc error: %s", resp.body)
	}
}

func TestSDKLocalhostProtection(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(mcpserver.NewHandler(mcpserver.NewServer(testVersion(), nil, nil)))
	defer srv.Close()

	resp := call(t, http.MethodPost, srv.URL, initializeBody(7), "evil.example")
	if resp.status != http.StatusForbidden {
		t.Fatalf("non-loopback Host status = %d, want 403; body = %s", resp.status, resp.body)
	}
}
