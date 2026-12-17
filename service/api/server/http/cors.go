// Copyright 2020 Asim Aslam
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     https://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.
//
// Original source: github.com/micro/go-micro/v3/api/server/cors/cors.go

package http

import (
	"net/http"
	"os"
	"strings"
)

// CORSAllowedOriginsEnv configures a comma separated whitelist of origins
// allowed to call the API with credentials. When unset, any origin is allowed
// without credentials.
const CORSAllowedOriginsEnv = "MICRO_API_CORS_ALLOWED_ORIGINS"

// CombinedCORSHandler wraps a server and provides CORS headers
func CombinedCORSHandler(h http.Handler) http.Handler {
	return corsHandler{h}
}

type corsHandler struct {
	handler http.Handler
}

func (c corsHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	SetHeaders(w, r)

	if r.Method == "OPTIONS" {
		return
	}

	c.handler.ServeHTTP(w, r)
}

func allowedOrigins() []string {
	raw := os.Getenv(CORSAllowedOriginsEnv)
	if raw == "" {
		return nil
	}
	var origins []string
	for _, o := range strings.Split(raw, ",") {
		if o = strings.TrimSpace(o); o != "" {
			origins = append(origins, o)
		}
	}
	return origins
}

func originAllowed(origin string, allowed []string) bool {
	for _, o := range allowed {
		if o == "*" || o == origin {
			return true
		}
	}
	return false
}

// SetHeaders sets the CORS headers
func SetHeaders(w http.ResponseWriter, r *http.Request) {
	set := func(w http.ResponseWriter, k, v string) {
		if v := w.Header().Get(k); len(v) > 0 {
			return
		}
		w.Header().Set(k, v)
	}

	origin := r.Header.Get("Origin")
	allowed := allowedOrigins()

	if len(allowed) > 0 {
		// Explicit whitelist: reflect only allowed origins and allow credentials.
		if origin == "" {
			return
		}
		w.Header().Add("Vary", "Origin")
		if !originAllowed(origin, allowed) {
			return
		}
		set(w, "Access-Control-Allow-Origin", origin)
		set(w, "Access-Control-Allow-Credentials", "true")
	} else {
		// No whitelist configured: allow any origin, but never with credentials.
		set(w, "Access-Control-Allow-Origin", "*")
	}

	set(w, "Access-Control-Allow-Methods", "POST, PATCH, GET, OPTIONS, PUT, DELETE")
	set(w, "Access-Control-Allow-Headers", "Accept, Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization, Micro-Namespace")
}
