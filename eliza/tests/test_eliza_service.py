"""End-to-end tests for the Eliza service over an in-memory Connect transport.

The Connect layer is exercised with real service implementations and transports
(see conftest.py). The LLM is made deterministic with PydanticAI's own test
models via `agent.override(...)` — the framework's testing facility, not a mock.
"""

from __future__ import annotations

import pytest
from connectrpc.code import Code
from connectrpc.errors import ConnectError
from pydantic_ai.models.function import FunctionModel
from pydantic_ai.models.test import TestModel

from eliza.agent import eliza_agent
from eliza.gen.connectrpc.eliza.v1.eliza_pb import (
    IntroduceRequest,
    SayRequest,
    TellRequest,
)

ADA_KEY = {"authorization": "sk-ada"}


async def test_say_returns_agent_reply(eliza_client):
    with eliza_agent.override(model=TestModel(custom_output_text="I hear you.")):
        response = await eliza_client.say(
            SayRequest(sentence="I feel stuck."), headers=ADA_KEY
        )
    assert response.sentence == "I hear you."


async def test_tell_streams_reply(eliza_client):
    with eliza_agent.override(model=TestModel(custom_output_text="Tell me more.")):
        chunks = [
            resp.sentence
            async for resp in eliza_client.tell(
                TellRequest(sentence="hello"), headers=ADA_KEY
            )
        ]
    assert "".join(chunks) == "Tell me more."


async def test_introduce_streams_greeting(eliza_client):
    with eliza_agent.override(
        model=TestModel(custom_output_text="Hello Ada, I'm ELIZA.")
    ):
        chunks = [
            resp.sentence
            async for resp in eliza_client.introduce(
                IntroduceRequest(name=""), headers=ADA_KEY
            )
        ]
    assert "".join(chunks) == "Hello Ada, I'm ELIZA."


async def test_missing_key_is_unauthenticated(eliza_client):
    with pytest.raises(ConnectError) as exc_info:
        await eliza_client.say(SayRequest(sentence="hi"))
    assert exc_info.value.code == Code.UNAUTHENTICATED


async def test_unknown_key_is_unauthenticated(eliza_client):
    with pytest.raises(ConnectError) as exc_info:
        await eliza_client.say(
            SayRequest(sentence="hi"), headers={"authorization": "sk-nope"}
        )
    assert exc_info.value.code == Code.UNAUTHENTICATED


async def test_introduce_names_caller_from_key(eliza_client):
    # request.name is ignored — the greeting's name comes from the API key,
    # resolved by the auth service. Force the fallback path with a failing model
    # so the assertion doesn't depend on generated LLM text.
    async def fail_stream(messages, info):
        raise RuntimeError("model unavailable")
        yield ""  # pragma: no cover - marks this an async generator

    with eliza_agent.override(model=FunctionModel(stream_function=fail_stream)):
        chunks = [
            resp.sentence
            async for resp in eliza_client.introduce(
                IntroduceRequest(name="Ignored"), headers=ADA_KEY
            )
        ]
    text = "".join(chunks)
    assert "Ada" in text
    assert "Ignored" not in text
