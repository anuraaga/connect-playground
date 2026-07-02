// Copyright 2026 The Connect Playground Authors
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//      http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

// Command auth runs the playground auth service.
package main

import (
	_ "embed"
	"log/slog"
	"net/http"
	"os"

	"connectrpc.com/connect"
	"connectrpc.com/playground/auth/internal/authserver"
	"connectrpc.com/playground/auth/internal/gen/playground/auth/v1/authv1connect"
	"connectrpc.com/playground/auth/internal/interceptor"
	"connectrpc.com/playground/auth/internal/keystore"
	"golang.org/x/net/http2"
	"golang.org/x/net/http2/h2c"
)

// apiKeysYAML is the auth service's key database, baked into the binary.
//
//go:embed apikeys.yaml
var apiKeysYAML []byte

func main() {
	logger := slog.Default()

	store, err := keystore.Parse(apiKeysYAML)
	if err != nil {
		logger.Error("parse api keys", slog.String("error", err.Error()))
		os.Exit(1)
	}

	authServer := authserver.NewServer(authserver.WithKeystore(store))
	loggingInterceptor := interceptor.NewLogging(logger)

	mux := http.NewServeMux()
	path, handler := authv1connect.NewAuthServiceHandler(
		authServer,
		connect.WithInterceptors(loggingInterceptor),
	)
	mux.Handle(path, handler)
	// A plain HTTP 200 health check, served right alongside the Connect handler
	// on the same mux — no special health protocol needed.
	mux.HandleFunc("/health", func(responseWriter http.ResponseWriter, _ *http.Request) {
		responseWriter.WriteHeader(http.StatusOK)
	})

	port := os.Getenv("PORT")
	if port == "" {
		port = "8081"
	}
	listenAddr := ":" + port
	logger.Info("auth service listening", slog.String("addr", listenAddr))

	httpServer := &http.Server{
		Addr:    listenAddr,
		Handler: h2c.NewHandler(mux, &http2.Server{}),
	}
	if err := httpServer.ListenAndServe(); err != nil {
		logger.Error("server stopped", slog.String("error", err.Error()))
		os.Exit(1)
	}
}
