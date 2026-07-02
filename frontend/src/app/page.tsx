"use client";

import { useEffect, useRef, useState } from "react";
import { ConnectError } from "@connectrpc/connect";
import type { User } from "@/gen/playground/frontend/v1/frontend_pb";
import { frontendClient } from "@/lib/client";

interface ChatMessage {
  id: number;
  author: "user" | "eliza";
  text: string;
}

let nextId = 0;
function makeId(): number {
  nextId += 1;
  return nextId;
}

export default function Home() {
  const [user, setUser] = useState<User | undefined>(undefined);
  const [messages, setMessages] = useState<ChatMessage[]>([]);
  const [input, setInput] = useState("");
  const [busy, setBusy] = useState(false);
  const [awaiting, setAwaiting] = useState(false);
  const [error, setError] = useState<string | undefined>(undefined);
  const started = useRef(false);
  const scrollRef = useRef<HTMLDivElement>(null);

  // Resolve the session (badge) and stream the greeting once on load.
  useEffect(() => {
    if (started.current) {
      return;
    }
    started.current = true;

    void (async () => {
      try {
        const res = await frontendClient.getSession({});
        setUser(res.user);
      } catch (err) {
        setError(describe(err));
      }
    })();

    void (async () => {
      try {
        // The greeting streams in as LLM deltas, which we accumulate into one
        // growing bubble.
        let introId: number | null = null;
        let text = "";
        for await (const res of frontendClient.greet({})) {
          text += res.text;
          if (introId === null) {
            const id = makeId();
            introId = id;
            setMessages((prev) => [...prev, { id, author: "eliza", text }]);
          } else {
            const id = introId;
            setMessages((prev) => prev.map((m) => (m.id === id ? { ...m, text } : m)));
          }
        }
      } catch (err) {
        setError(describe(err));
      }
    })();
  }, []);

  useEffect(() => {
    scrollRef.current?.scrollTo({ top: scrollRef.current.scrollHeight, behavior: "smooth" });
  }, [messages]);

  async function send(event: React.FormEvent) {
    event.preventDefault();
    const sentence = input.trim();
    if (sentence === "" || busy) {
      return;
    }
    setInput("");
    setError(undefined);
    setMessages((prev) => [...prev, { id: makeId(), author: "user", text: sentence }]);
    setBusy(true);
    setAwaiting(true);
    try {
      // Stream the reply, accumulating deltas into one growing bubble.
      let replyId: number | null = null;
      let text = "";
      for await (const res of frontendClient.sendMessage({ text: sentence })) {
        text += res.text;
        if (replyId === null) {
          const id = makeId();
          replyId = id;
          setAwaiting(false);
          setMessages((prev) => [...prev, { id, author: "eliza", text }]);
        } else {
          const id = replyId;
          setMessages((prev) => prev.map((m) => (m.id === id ? { ...m, text } : m)));
        }
      }
    } catch (err) {
      setError(describe(err));
    } finally {
      setBusy(false);
      setAwaiting(false);
    }
  }

  return (
    <main className="mx-auto flex h-screen max-w-2xl flex-col px-4">
      <header className="flex items-center justify-between border-b border-neutral-800 py-4">
        <div>
          <h1 className="text-lg font-semibold tracking-tight">Eliza</h1>
          <p className="text-xs text-neutral-500">Connect · Go auth · Python LLM · TypeScript BFF</p>
        </div>
        <ProfileBadge user={user} />
      </header>

      <div ref={scrollRef} className="flex-1 space-y-3 overflow-y-auto py-6">
        {messages.map((message) => (
          <Bubble key={message.id} message={message} />
        ))}
        {awaiting && <TypingIndicator />}
      </div>

      {error !== undefined && (
        <p className="mb-2 rounded-md bg-red-950/60 px-3 py-2 text-sm text-red-300">{error}</p>
      )}

      <form onSubmit={send} className="mb-6 flex gap-2">
        <input
          value={input}
          onChange={(event) => setInput(event.target.value)}
          placeholder="Tell Eliza what's on your mind…"
          className="flex-1 rounded-full border border-neutral-700 bg-neutral-900 px-4 py-2.5 text-sm outline-none placeholder:text-neutral-600 focus:border-neutral-500"
        />
        <button
          type="submit"
          disabled={busy || input.trim() === ""}
          className="rounded-full bg-neutral-100 px-5 py-2.5 text-sm font-medium text-neutral-900 transition hover:bg-white disabled:opacity-40"
        >
          Send
        </button>
      </form>
    </main>
  );
}

function ProfileBadge({ user }: { user: User | undefined }) {
  if (user === undefined) {
    return <div className="h-9 w-32 animate-pulse rounded-full bg-neutral-900" />;
  }
  return (
    <div className="flex items-center gap-2.5">
      <div className="text-right">
        <div className="text-sm font-medium leading-tight">{user.displayName}</div>
        <div className="max-w-[14rem] truncate text-xs text-neutral-500">{user.tagline}</div>
      </div>
      <span className="grid h-9 w-9 place-items-center rounded-full bg-neutral-800 text-lg">
        {user.avatar}
      </span>
    </div>
  );
}

function Bubble({ message }: { message: ChatMessage }) {
  const isUser = message.author === "user";
  return (
    <div className={isUser ? "flex justify-end" : "flex justify-start"}>
      <div
        className={
          isUser
            ? "max-w-[80%] rounded-2xl rounded-br-sm bg-neutral-100 px-4 py-2 text-sm text-neutral-900"
            : "max-w-[80%] rounded-2xl rounded-bl-sm bg-neutral-800 px-4 py-2 text-sm text-neutral-100"
        }
      >
        {message.text}
      </div>
    </div>
  );
}

function TypingIndicator() {
  return (
    <div className="flex justify-start">
      <div className="flex gap-1 rounded-2xl rounded-bl-sm bg-neutral-800 px-4 py-3">
        <Dot delay="0ms" />
        <Dot delay="150ms" />
        <Dot delay="300ms" />
      </div>
    </div>
  );
}

function Dot({ delay }: { delay: string }) {
  return (
    <span
      className="h-1.5 w-1.5 animate-bounce rounded-full bg-neutral-500"
      style={{ animationDelay: delay }}
    />
  );
}

function describe(err: unknown): string {
  if (err instanceof ConnectError) {
    return `${err.code}: ${err.rawMessage}`;
  }
  return err instanceof Error ? err.message : "unexpected error";
}
