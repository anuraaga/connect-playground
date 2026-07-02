"""Shared fixtures for the Eliza service tests.

Follows the connect-python testing guide: real service implementations reached
through pyqwest's in-memory ASGI transport, exercising the full Connect stack
(routing, serialization, the auth interceptor) with no network and no mock
clients. The auth dependency is a real (in-memory) AuthService, not a stubbed
client — the whole chain runs through Connect exactly as it does in production.
"""

from __future__ import annotations

from typing import TYPE_CHECKING

import pytest
from connectrpc.code import Code
from connectrpc.errors import ConnectError
from pyqwest import Client
from pyqwest.testing import ASGITransport

from eliza.auth import AuthInterceptor
from eliza.gen.connectrpc.eliza.v1.eliza_connect import (
    ElizaServiceASGIApplication,
    ElizaServiceClient,
)
from eliza.gen.playground.auth.v1.auth_connect import (
    AuthService,
    AuthServiceASGIApplication,
    AuthServiceClient,
)
from eliza.gen.playground.auth.v1.auth_pb import (
    AuthenticateRequest,
    AuthenticateResponse,
    Profile,
)
from eliza.service import ElizaServiceImpl

if TYPE_CHECKING:
    from connectrpc.request import RequestContext

ADA = Profile(
    id="user_ada",
    display_name="Ada",
    avatar_url="🧮",
    tagline="a precise, analytical mind who likes to ask why",
)
_KEYS = {"sk-ada": ADA}


class StubAuthService(AuthService):
    """An in-memory AuthService mirroring the Go service's behavior.

    Resolves the API key from the request headers, exactly as the real service
    does, so the Eliza auth interceptor is tested against a real Connect server.
    """

    async def authenticate(
        self,
        request: AuthenticateRequest,
        ctx: RequestContext,  # type: ignore[type-arg]
    ) -> AuthenticateResponse:
        key = ctx.request_headers.get("authorization")
        profile = _KEYS.get(key or "")
        if profile is None:
            raise ConnectError(Code.UNAUTHENTICATED, "unknown or missing api key")
        return AuthenticateResponse(profile=profile)


@pytest.fixture
def eliza_client() -> ElizaServiceClient:
    """An ElizaServiceClient that calls the real service over in-memory transport.

    The Eliza service's auth interceptor calls a real (in-memory) auth service,
    so authentication, identity resolution, and streaming all run through the
    genuine Connect stack.
    """
    auth_app = AuthServiceASGIApplication(StubAuthService())
    auth_client = AuthServiceClient(
        "http://auth", http_client=Client(ASGITransport(auth_app))
    )
    eliza_app = ElizaServiceASGIApplication(
        ElizaServiceImpl(), interceptors=[AuthInterceptor(auth_client)]
    )
    return ElizaServiceClient(
        "http://eliza", http_client=Client(ASGITransport(eliza_app))
    )
