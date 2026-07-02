"""PydanticAI agent configured for Ollama.

Uses OpenAIChatModel with an OpenAIProvider pointed at the Ollama
OpenAI-compatible endpoint.  The agent plays the role of ELIZA, the
classic Rogerian therapist chatbot, personalized per caller using the
Profile resolved by the auth interceptor.
"""

from __future__ import annotations

import dataclasses
import os

from pydantic_ai import Agent, RunContext
from pydantic_ai.models.openai import OpenAIChatModel
from pydantic_ai.providers.openai import OpenAIProvider

OLLAMA_BASE_URL: str = os.environ.get("OLLAMA_BASE_URL", "http://localhost:11434")
OLLAMA_MODEL: str = os.environ.get("OLLAMA_MODEL", "qwen2.5:0.5b")


@dataclasses.dataclass
class ElizaDeps:
    """Dependencies injected into the agent per request."""

    display_name: str
    tagline: str


def _make_model() -> OpenAIChatModel:
    return OpenAIChatModel(
        OLLAMA_MODEL,
        provider=OpenAIProvider(base_url=f"{OLLAMA_BASE_URL}/v1", api_key="ollama"),
    )


eliza_agent: Agent[ElizaDeps, str] = Agent(
    _make_model(),
    deps_type=ElizaDeps,
    # Static part of the system prompt — always applied.
    system_prompt=(
        "You are ELIZA, a Rogerian psychotherapist. "
        "Respond with empathy, reflect the user's feelings back at them, "
        "and ask open-ended clarifying questions. "
        "Keep each reply to 1-3 sentences."
    ),
)


@eliza_agent.system_prompt
def personalize(ctx: RunContext[ElizaDeps]) -> str:
    """Append caller-specific context to the system prompt."""
    parts = [f"The caller's name is {ctx.deps.display_name}."]
    if ctx.deps.tagline:
        parts.append(
            f"Here is a hint about them: {ctx.deps.tagline}. "
            "Use this to make your responses feel more personal."
        )
    return " ".join(parts)
