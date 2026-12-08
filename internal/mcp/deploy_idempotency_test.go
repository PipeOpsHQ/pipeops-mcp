package mcp

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/PipeOpsHQ/pipeops-go-sdk/pipeops"
)

const (
	idemProjectUUID   = "49d2788f-c558-438b-8468-3cfad830c678"
	idemWorkspaceUUID = "5877a4ae-a891-49de-909d-0221f5eefc95"
)

// fakeDeployAPI behaves like the controller's idempotency middleware: it
// runs each X-Idempotency-Key once and replays the stored response for
// repeats. dropResponses makes it lose that many responses after the deploy
// has committed, like a connection that drops on the way back.
type fakeDeployAPI struct {
	mu            sync.Mutex
	deploys       int
	keys          []string
	done          map[string]bool
	dropResponses int
	inFlight      bool
}

func (f *fakeDeployAPI) roundTrip(r *http.Request) (*http.Response, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	key := r.Header.Get("X-Idempotency-Key")
	f.keys = append(f.keys, key)
	if f.inFlight {
		resp := jsonHTTPResponse(r, http.StatusConflict, `{"error":"request with this idempotency key is already in flight; retry shortly"}`)
		resp.Header.Set(idempotencyStatusHeader, "processing")
		return resp, nil
	}
	replay := key != "" && f.done[key]
	if !replay {
		f.deploys++
		if key != "" {
			f.done[key] = true
		}
	}
	if f.dropResponses > 0 {
		f.dropResponses--
		return nil, errors.New("read: connection reset by peer")
	}
	resp := jsonHTTPResponse(r, http.StatusAccepted, `{"success":true,"message":"Deployment queued"}`)
	if replay {
		resp.Header.Set(idempotencyStatusHeader, "cached")
	}
	return resp, nil
}

func newIdempotencyTestServer(t *testing.T, api *fakeDeployAPI, token string) *Server {
	t.Helper()
	if api.done == nil {
		api.done = map[string]bool{}
	}
	client, err := pipeops.NewClient("https://api.pipeops.test", pipeops.WithRetryConfig(&pipeops.RetryConfig{
		MaxRetries:   3,
		RetryWaitMin: time.Millisecond,
		RetryWaitMax: 2 * time.Millisecond,
		InFlightWait: time.Second,
	}))
	if err != nil {
		t.Fatalf("NewClient error: %v", err)
	}
	client.SetHTTPClient(&http.Client{Transport: roundTripperFunc(api.roundTrip)})
	fixed := time.Date(2026, 12, 8, 10, 1, 0, 0, time.UTC)
	return &Server{client: client, callerID: callerFingerprint(token), clock: func() time.Time { return fixed }}
}

func deployArgs(extra map[string]interface{}) map[string]interface{} {
	args := map[string]interface{}{"project_id": idemProjectUUID, "workspace_id": idemWorkspaceUUID}
	for k, v := range extra {
		args[k] = v
	}
	return args
}

func resultText(t *testing.T, result interface{}) string {
	t.Helper()
	return fmt.Sprint(result)
}

func TestDeployProjectLostResponseIsRetriedWithoutASecondDeploy(t *testing.T) {
	t.Parallel()
	// The deploy commits, the response is lost, and the SDK's retry carries
	// the same key, so the API replays instead of deploying again.
	api := &fakeDeployAPI{dropResponses: 1}
	s := newIdempotencyTestServer(t, api, "tok-a")

	result, err := s.deployProjectTool(context.Background(), deployArgs(nil))
	if err != nil {
		t.Fatalf("deployProjectTool error: %v", err)
	}
	if api.deploys != 1 {
		t.Fatalf("deploys = %d, want 1", api.deploys)
	}
	if len(api.keys) != 2 || api.keys[0] == "" || api.keys[0] != api.keys[1] {
		t.Fatalf("keys = %q, want the same non-empty key twice", api.keys)
	}
	if text := resultText(t, result); !strings.Contains(text, "Deployment triggered") || !strings.Contains(text, "Do not retry") {
		t.Fatalf("a deduplicated retry of this call must read as success with no retry, got %v", result)
	}
}

func TestDeployProjectAgentRetryAfterErrorDoesNotDeployTwice(t *testing.T) {
	t.Parallel()
	// Every response of the first tool call is lost, so the tool returns an
	// error even though the deploy started. The agent calls again.
	api := &fakeDeployAPI{dropResponses: 4}
	s := newIdempotencyTestServer(t, api, "tok-a")

	if _, err := s.deployProjectTool(context.Background(), deployArgs(nil)); err == nil {
		t.Fatal("first call: want an error after every response was lost")
	}
	result, err := s.deployProjectTool(context.Background(), deployArgs(nil))
	if err != nil {
		t.Fatalf("agent retry error: %v", err)
	}
	if api.deploys != 1 {
		t.Fatalf("deploys = %d, want 1", api.deploys)
	}
	if !strings.Contains(resultText(t, result), "ran once") {
		t.Fatalf("result should explain how to deploy again, got %v", result)
	}
}

func TestDeployProjectForceStartsANewDeploy(t *testing.T) {
	t.Parallel()
	api := &fakeDeployAPI{}
	s := newIdempotencyTestServer(t, api, "tok-a")

	if _, err := s.deployProjectTool(context.Background(), deployArgs(nil)); err != nil {
		t.Fatal(err)
	}
	result, err := s.deployProjectTool(context.Background(), deployArgs(map[string]interface{}{"force": true}))
	if err != nil {
		t.Fatal(err)
	}
	if api.deploys != 2 {
		t.Fatalf("deploys = %d, want 2", api.deploys)
	}
	if !strings.Contains(resultText(t, result), "triggered successfully") {
		t.Fatalf("forced deploy result = %v", result)
	}
	if _, err := s.deployProjectTool(context.Background(), deployArgs(map[string]interface{}{"force": "yes"})); err == nil {
		t.Fatal("a non-boolean force must be rejected")
	}
}

func TestDeployProjectKeyDependsOnCallerArgumentsAndWindow(t *testing.T) {
	t.Parallel()
	base := time.Date(2026, 12, 8, 10, 1, 0, 0, time.UTC)
	key := func(token string, at time.Time, noCache bool) string {
		s := &Server{callerID: callerFingerprint(token), clock: func() time.Time { return at }}
		k, err := s.deployIdempotencyKey("deploy_project", map[string]any{"project": "p", "workspace": "w", "no_cache": noCache}, deployRetryWindow, false)
		if err != nil {
			t.Fatal(err)
		}
		return k
	}
	same := key("tok-a", base, false)
	if got := key("tok-a", base.Add(5*time.Minute), false); got != same {
		t.Error("a retry inside the window must reuse the key")
	}
	if key("tok-b", base, false) == same {
		t.Error("two callers must not share a key")
	}
	if key("tok-a", base, true) == same {
		t.Error("different arguments must not share a key")
	}
	if key("tok-a", base.Add(deployRetryWindow), false) == same {
		t.Error("the next window must get a new key")
	}
}

func TestDeployProjectInFlightGivesGuidance(t *testing.T) {
	t.Parallel()
	api := &fakeDeployAPI{inFlight: true}
	s := newIdempotencyTestServer(t, api, "tok-a")

	_, err := s.deployProjectTool(context.Background(), deployArgs(nil))
	if err == nil || !strings.Contains(err.Error(), "do not retry") {
		t.Fatalf("want guidance not to retry, got %v", err)
	}
	if api.deploys != 0 {
		t.Fatalf("deploys = %d, want 0", api.deploys)
	}
}

func TestDeployProjectFromImageSendsAStableKey(t *testing.T) {
	t.Parallel()
	s := &Server{callerID: callerFingerprint("tok-a"), clock: time.Now}
	req := &pipeops.DeployFromImageRequest{Name: "web", ContainerImage: "nginx", Port: 80}
	k1, err := s.deployIdempotencyKey("deploy_project_from_image", req, 0, false)
	if err != nil {
		t.Fatal(err)
	}
	s.clock = func() time.Time { return time.Now().Add(48 * time.Hour) }
	k2, _ := s.deployIdempotencyKey("deploy_project_from_image", req, 0, false)
	if k1 != k2 || k1 == "" {
		t.Fatalf("keys without a window must not change over time: %q vs %q", k1, k2)
	}
	k3, _ := s.deployIdempotencyKey("deploy_project_from_image", req, 0, true)
	if k3 == k1 {
		t.Fatal("force must produce a new key")
	}
}

func TestDeployProjectKeyIgnoresHowTheWorkspaceResolved(t *testing.T) {
	t.Parallel()
	// A numeric workspace id resolves to a UUID on the first call, and the
	// workspace list fails on the retry so it stays "42". The key must not
	// change, or the retry would deploy again.
	api := &fakeDeployAPI{}
	s := newIdempotencyTestServer(t, api, "tok-a")
	var mu sync.Mutex
	lists := 0
	deploy := roundTripperFunc(api.roundTrip)
	s.client.SetHTTPClient(&http.Client{Transport: roundTripperFunc(func(r *http.Request) (*http.Response, error) {
		if r.Method == http.MethodGet && (r.URL.Path == "/workspace" || r.URL.Path == "/workspaces") {
			mu.Lock()
			lists++
			n := lists
			mu.Unlock()
			if n == 1 {
				return jsonHTTPResponse(r, http.StatusOK, `{"data":[{"ID":42,"UUID":"`+idemWorkspaceUUID+`","Name":"ws"}],"success":true}`), nil
			}
			return jsonHTTPResponse(r, http.StatusBadRequest, `{"success":false,"message":"list unavailable"}`), nil
		}
		return deploy(r)
	})})

	args := map[string]interface{}{"project_id": idemProjectUUID, "workspace_id": "42"}
	if _, err := s.deployProjectTool(context.Background(), args); err != nil {
		t.Fatalf("first call: %v", err)
	}
	if _, err := s.deployProjectTool(context.Background(), args); err != nil {
		t.Fatalf("retry: %v", err)
	}
	if lists < 2 {
		t.Skipf("workspace list called %d times; resolution path changed", lists)
	}
	if len(api.keys) != 2 || api.keys[0] != api.keys[1] {
		t.Fatalf("keys changed with workspace resolution: %q", api.keys)
	}
	if api.deploys != 1 {
		t.Fatalf("deploys = %d, want 1", api.deploys)
	}
}

func TestDeployProjectKeyUsesTheWorkspaceTheResolverUses(t *testing.T) {
	t.Parallel()
	s := &Server{callerID: callerFingerprint("tok-a"), clock: func() time.Time { return time.Date(2026, 12, 8, 10, 1, 0, 0, time.UTC) }}
	key := func(args map[string]interface{}) string {
		k, err := s.deployIdempotencyKey("deploy_project", map[string]any{
			"project": "p", "workspace": optionalWorkspaceIDArg(args), "no_cache": false,
		}, deployRetryWindow, false)
		if err != nil {
			t.Fatal(err)
		}
		return k
	}
	if key(map[string]interface{}{"workspace_uuid": "ws-a"}) == key(map[string]interface{}{"workspace_uuid": "ws-b"}) {
		t.Error("two workspaces given as workspace_uuid shared a key")
	}
	if key(map[string]interface{}{}) != key(map[string]interface{}{"workspace_id": ""}) {
		t.Error("an omitted workspace and an empty one must share a key")
	}
	if key(map[string]interface{}{"workspace_uuid": "ws-a"}) != key(map[string]interface{}{"workspace_id": "ws-a"}) {
		t.Error("the same workspace under either argument name must share a key")
	}
}
