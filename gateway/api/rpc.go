package api

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/micro-community/micro/v6/client"
	"github.com/micro-community/micro/v6/codec/bytes"
)

// RPCRequest describes one JSON RPC call accepted by NewRPCHandler.
type RPCRequest struct {
	Service  string          `json:"service"`
	Endpoint string          `json:"endpoint"`
	Request  json.RawMessage `json:"request"`
}

// NewRPCHandler exposes a minimal JSON-to-RPC endpoint. It is an own
// HandlerRegistrar building block; routing, middleware and authentication stay
// with the caller.
func NewRPCHandler(cli client.Client, timeout time.Duration) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			w.Header().Set("Allow", http.MethodPost)
			writeRPCError(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}
		var input RPCRequest
		r.Body = http.MaxBytesReader(w, r.Body, 4<<20)
		if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
			writeRPCError(w, http.StatusBadRequest, err.Error())
			return
		}
		if input.Service == "" || input.Endpoint == "" {
			writeRPCError(w, http.StatusBadRequest, "service and endpoint are required")
			return
		}
		if len(input.Request) == 0 {
			input.Request = json.RawMessage(`{}`)
		}
		ctx := r.Context()
		if timeout > 0 {
			var cancel context.CancelFunc
			ctx, cancel = context.WithTimeout(ctx, timeout)
			defer cancel()
		}
		req := cli.NewRequest(input.Service, input.Endpoint, &bytes.Frame{Data: input.Request})
		var response bytes.Frame
		if err := cli.Call(ctx, req, &response); err != nil {
			writeRPCError(w, http.StatusBadGateway, err.Error())
			return
		}
		if len(response.Data) > 0 && !json.Valid(response.Data) {
			writeRPCError(w, http.StatusBadGateway, "RPC response is not valid JSON")
			return
		}
		w.Header().Set("Content-Type", "application/json")
		if len(response.Data) == 0 {
			_, _ = w.Write([]byte("{}\n"))
			return
		}
		_, _ = w.Write(response.Data)
		_, _ = w.Write([]byte("\n"))
	})
}

func writeRPCError(w http.ResponseWriter, status int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": fmt.Sprint(message)})
}
