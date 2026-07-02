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

// Package interceptor provides Connect interceptors for the auth service.
package interceptor

import (
	"context"
	"errors"
	"log/slog"

	"connectrpc.com/connect"
)

// NewLogging returns a UnaryInterceptorFunc that logs each RPC call at info
// level, including the procedure name and result code.
func NewLogging(logger *slog.Logger) connect.UnaryInterceptorFunc {
	return connect.UnaryInterceptorFunc(func(next connect.UnaryFunc) connect.UnaryFunc {
		return connect.UnaryFunc(func(ctx context.Context, req connect.AnyRequest) (connect.AnyResponse, error) {
			procedure := req.Spec().Procedure
			response, err := next(ctx, req)
			if err != nil {
				var connectErr *connect.Error
				if errors.As(err, &connectErr) {
					logger.InfoContext(ctx, "rpc call",
						slog.String("procedure", procedure),
						slog.String("code", connectErr.Code().String()),
					)
				} else {
					logger.InfoContext(ctx, "rpc call",
						slog.String("procedure", procedure),
						slog.String("error", err.Error()),
					)
				}
			} else {
				logger.InfoContext(ctx, "rpc call",
					slog.String("procedure", procedure),
					slog.String("code", "ok"),
				)
			}
			return response, err
		})
	})
}
