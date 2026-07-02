import type { Interceptor } from "@connectrpc/connect";
import { authClient } from "./clients";
import { requireStore } from "./context";

// authenticate is the BFF's inbound auth middleware. Like the Python service, it
// authenticates by *calling the auth service* rather than inspecting the key
// itself, then stashes the resolved profile in the request store for handlers
// to read. An unknown key makes AuthService.Authenticate throw Unauthenticated,
// which propagates out as the BFF's response.
//
// This runs on every inbound RPC, so the auth service is hit once here on top of
// the once Eliza hits it downstream — the demo's "auth sees ~2x the traffic"
// story made literal.
export const authenticate: Interceptor = (next) => async (req) => {
  const store = requireStore();
  const { profile } = await authClient.authenticate({});
  store.profile = profile;
  return next(req);
};
