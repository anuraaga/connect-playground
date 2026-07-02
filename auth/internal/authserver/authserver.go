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

// Package authserver implements the playground.auth.v1.AuthService.
package authserver

import (
	"context"
	"errors"

	"connectrpc.com/connect"
	authv1 "connectrpc.com/playground/auth/internal/gen/playground/auth/v1"
	"connectrpc.com/playground/auth/internal/gen/playground/auth/v1/authv1connect"
	"connectrpc.com/playground/auth/internal/keystore"
)

// Option configures a Server.
type Option func(*Server)

// WithKeystore sets the keystore used to resolve API keys.
func WithKeystore(store *keystore.Keystore) Option {
	return func(s *Server) {
		s.keystore = store
	}
}

// Server implements authv1connect.AuthServiceHandler.
type Server struct {
	authv1connect.UnimplementedAuthServiceHandler
	keystore *keystore.Keystore
}

// NewServer constructs a Server, applying the provided options.
func NewServer(opts ...Option) *Server {
	server := &Server{}
	for _, opt := range opts {
		opt(server)
	}
	return server
}

// Authenticate resolves the caller's profile from the Authorization header.
// It returns CodeUnauthenticated when the key is unknown or absent.
func (s *Server) Authenticate(
	_ context.Context,
	req *connect.Request[authv1.AuthenticateRequest],
) (*connect.Response[authv1.AuthenticateResponse], error) {
	apiKey := req.Header().Get("Authorization")
	if apiKey == "" {
		return nil, connect.NewError(connect.CodeUnauthenticated, errors.New("unknown or missing api key"))
	}
	profile, ok := s.keystore.Lookup(apiKey)
	if !ok {
		return nil, connect.NewError(connect.CodeUnauthenticated, errors.New("unknown or missing api key"))
	}
	return connect.NewResponse(&authv1.AuthenticateResponse{Profile: profile}), nil
}
