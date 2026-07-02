"""Starlette ASGI application.

Mounts the ElizaServiceASGIApplication with the auth interceptor. Serve it with
any ASGI server, e.g. `uvicorn eliza.app:app`.
"""

from __future__ import annotations

from typing import TYPE_CHECKING, cast

from starlette.applications import Starlette
from starlette.responses import PlainTextResponse
from starlette.routing import Mount, Route

from eliza.auth import AUTH_URL, AuthInterceptor, make_auth_client
from eliza.gen.connectrpc.eliza.v1.eliza_connect import ElizaServiceASGIApplication
from eliza.service import ElizaServiceImpl

if TYPE_CHECKING:
    from starlette.types import ASGIApp

_auth_client = make_auth_client(AUTH_URL)
_auth_interceptor = AuthInterceptor(_auth_client)

_eliza_asgi = ElizaServiceASGIApplication(
    ElizaServiceImpl(), interceptors=[_auth_interceptor]
)

app = Starlette(
    routes=[
        # A plain HTTP 200 health check, mounted next to the Connect app — no
        # special health protocol needed.
        Route("/health", lambda _: PlainTextResponse("OK")),
        Mount(_eliza_asgi.path, cast("ASGIApp", _eliza_asgi)),
    ]
)
