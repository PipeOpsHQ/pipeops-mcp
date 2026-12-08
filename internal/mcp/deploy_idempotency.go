package mcp

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/PipeOpsHQ/pipeops-go-sdk/pipeops"
)

// deployRetryWindow is how long an identical deploy call is treated as a
// retry of the previous one. Agents retry a failed deploy within seconds or
// minutes; a deliberate second deploy of the same thing inside the window is
// reported as already triggered, and the tool's force argument starts a new
// one.
const deployRetryWindow = 10 * time.Minute

// idempotencyStatusHeader is how the API marks a response that is not from a
// fresh run: "cached" for a replay, "processing" for a request still running.
const idempotencyStatusHeader = "X-Idempotency-Status"

func callerFingerprint(token string) string {
	if token == "" {
		return ""
	}
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:8])
}

// deployIdempotencyKey returns the X-Idempotency-Key for a deploy tool call.
//
// The key is derived from the caller, the tool and its arguments, so an
// agent that repeats the same call after an error (when the deploy may have
// started even though the response was lost) sends the same key and the API
// runs the deploy once. It does not depend on in-process state: the HTTP
// transport builds a new Server per request, and replicas share nothing.
//
// window > 0 limits a key to one time window of that length. window == 0
// gives a key without a time component. force returns a fresh random key,
// which still makes the SDK's own retries safe.
func (s *Server) deployIdempotencyKey(tool string, args any, window time.Duration, force bool) (string, error) {
	if force {
		b := make([]byte, 16)
		if _, err := rand.Read(b); err != nil {
			return "", fmt.Errorf("generate idempotency key: %w", err)
		}
		return "mcp-" + tool + "-" + hex.EncodeToString(b), nil
	}
	canonical, err := json.Marshal(args)
	if err != nil {
		return "", fmt.Errorf("fingerprint %s arguments: %w", tool, err)
	}
	h := sha256.New()
	for _, part := range []string{s.callerID, tool, string(canonical)} {
		h.Write([]byte(part))
		h.Write([]byte{0})
	}
	if window > 0 {
		// Windows are aligned to the clock. Without shared state there is
		// always a boundary: a retry made Δ seconds after the first call gets
		// a new key with probability Δ/window (about 2% for a 10s retry in a
		// 10 minute window). SDK retries are not affected: they reuse the key
		// already on the context.
		h.Write([]byte(strconv.FormatInt(s.now().UnixNano()/int64(window), 10)))
	}
	return "mcp-" + tool + "-" + hex.EncodeToString(h.Sum(nil)[:16]), nil
}

func (s *Server) now() time.Time {
	if s.clock != nil {
		return s.clock()
	}
	return time.Now()
}

// replayedDeploy reports whether the API answered from an earlier call with
// the same key instead of starting a new deploy.
func replayedDeploy(resp *http.Response) bool {
	return resp != nil && resp.Header.Get(idempotencyStatusHeader) == "cached"
}

// deployStillStarting rewrites the API's 409 for a request that is still
// running under the same key into guidance the agent can act on.
func deployStillStarting(err error, what string) error {
	var apiErr *pipeops.ErrorResponse
	if errors.As(err, &apiErr) && apiErr.Response != nil &&
		apiErr.Response.StatusCode == http.StatusConflict &&
		apiErr.Response.Header.Get(idempotencyStatusHeader) == "processing" {
		return fmt.Errorf("%s is already being started by an earlier identical call; do not retry it. Check the deployment status instead", what)
	}
	return nil
}

// withDeployKey attaches key to ctx for the SDK.
func withDeployKey(ctx context.Context, key string) context.Context {
	return pipeops.WithIdempotencyKey(ctx, key)
}
