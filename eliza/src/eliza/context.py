"""Ambient context for the resolved caller Profile.

The auth interceptor sets current_profile before the handler runs.
Handlers call get_profile() to read it.
"""

from __future__ import annotations

from contextvars import ContextVar
from typing import TYPE_CHECKING

from connectrpc.code import Code
from connectrpc.errors import ConnectError

if TYPE_CHECKING:
    from eliza.gen.playground.auth.v1.auth_pb import Profile

current_profile: ContextVar[Profile | None] = ContextVar(
    "current_profile", default=None
)


def get_profile() -> Profile:
    """Return the Profile resolved by the auth interceptor.

    Raises:
        ConnectError(UNAUTHENTICATED): if the contextvar was never set
            (should not happen in a properly wired server, but guards
            against programming mistakes).
    """
    profile = current_profile.get()
    if profile is None:
        raise ConnectError(Code.UNAUTHENTICATED, "no authenticated profile in context")
    return profile
