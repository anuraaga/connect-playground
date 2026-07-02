"""Auth interceptor.

Implements MetadataInterceptor: on every inbound RPC, reads the
'authorization' header, calls AuthService.Authenticate (forwarding that
header), and stashes the resolved Profile in the current_profile
contextvar.  Returns the ContextVar reset token so on_end can clean up.

Missing or unknown keys cause ConnectError(UNAUTHENTICATED) to propagate
from the auth client — no additional wrapping needed.
"""

from __future__ import annotations

import os
from typing import TYPE_CHECKING

from connectrpc.code import Code
from connectrpc.errors import ConnectError

from eliza.context import current_profile
from eliza.gen.playground.auth.v1.auth_connect import AuthServiceClient
from eliza.gen.playground.auth.v1.auth_pb import AuthenticateRequest

if TYPE_CHECKING:
    from contextvars import Token

    from connectrpc.request import RequestContext

_DEFAULT_AUTH_URL = "http://localhost:8081"

AUTH_URL: str = os.environ.get("AUTH_URL", _DEFAULT_AUTH_URL)


def make_auth_client(url: str = AUTH_URL) -> AuthServiceClient:
    """Construct an AuthServiceClient pointed at *url*."""
    return AuthServiceClient(url)


class AuthInterceptor:
    """A MetadataInterceptor that authenticates every inbound RPC.

    Conforms to the connectrpc.interceptor.MetadataInterceptor protocol
    (Protocol[T] with on_start -> T and on_end receiving T).
    """

    _client: AuthServiceClient

    def __init__(self, client: AuthServiceClient) -> None:
        self._client = client

    async def on_start(self, ctx: RequestContext) -> Token:  # type: ignore[type-arg]
        """Authenticate the caller before the handler runs.

        Reads the raw 'authorization' header value (the API key), calls
        AuthService.Authenticate forwarding that header, and stores the
        resolved Profile in the current_profile contextvar.

        Returns the contextvar reset token so on_end can clean up.
        """
        key = ctx.request_headers.get("authorization")
        if not key:
            raise ConnectError(Code.UNAUTHENTICATED, "missing authorization header")

        response = await self._client.authenticate(
            AuthenticateRequest(), headers={"authorization": key}
        )

        profile = response.profile
        if profile is None:
            raise ConnectError(
                Code.UNAUTHENTICATED, "no profile returned by auth service"
            )

        return current_profile.set(profile)

    async def on_end(
        self,
        token: Token,  # type: ignore[type-arg]
        ctx: RequestContext,
        error: Exception | None,
    ) -> None:
        """Reset the contextvar after the RPC completes."""
        current_profile.reset(token)
