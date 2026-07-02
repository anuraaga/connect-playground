import { AsyncLocalStorage } from "node:async_hooks";
import type { Profile } from "@/gen/playground/auth/v1/auth_pb";

// AuthStore is the request-scoped identity, carried implicitly for the lifetime
// of one BFF request. The API key is seeded synchronously from the inbound
// Authorization header (see pages/api/[[...connect]].ts); the profile is filled
// in by the auth interceptor once AuthService.Authenticate resolves it.
//
// Holding this in AsyncLocalStorage is the whole point: downstream Connect
// clients re-attach the key (see clients.ts) without any handler having to
// thread it through call arguments.
export interface AuthStore {
  apiKey: string;
  profile?: Profile;
}

export const authStore = new AsyncLocalStorage<AuthStore>();

// The header all services agree on (see CONTRACT.md): the raw API key, no
// "Bearer" scheme.
export const AUTH_HEADER = "authorization";

export function requireStore(): AuthStore {
  const store = authStore.getStore();
  if (store === undefined) {
    throw new Error("auth store accessed outside of a request scope");
  }
  return store;
}

// Downstream service addresses, overridable via env for non-local setups.
export const AUTH_URL = process.env.AUTH_URL ?? "http://localhost:8081";
export const ELIZA_URL = process.env.ELIZA_URL ?? "http://localhost:8080";
