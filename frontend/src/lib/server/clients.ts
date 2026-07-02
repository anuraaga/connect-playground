import { createClient, type Interceptor } from "@connectrpc/connect";
import { createConnectTransport } from "@connectrpc/connect-node";
import { ElizaService } from "@/gen/connectrpc/eliza/v1/eliza_pb";
import { AuthService } from "@/gen/playground/auth/v1/auth_pb";
import { AUTH_HEADER, AUTH_URL, ELIZA_URL, authStore } from "./context";

// propagateApiKey re-attaches the caller's API key from the ambient request
// store onto every outbound RPC. Because the key lives in AsyncLocalStorage,
// no handler has to pass it explicitly — this interceptor is the only place
// that knows the header exists.
const propagateApiKey: Interceptor = (next) => async (req) => {
  const store = authStore.getStore();
  if (store?.apiKey) {
    req.header.set(AUTH_HEADER, store.apiKey);
  }
  return next(req);
};

// All downstream calls are unary or server-streaming, both of which the Connect
// protocol carries over HTTP/1.1 — no HTTP/2 needed.
const elizaTransport = createConnectTransport({
  baseUrl: ELIZA_URL,
  httpVersion: "1.1",
  interceptors: [propagateApiKey],
});

const authTransport = createConnectTransport({
  baseUrl: AUTH_URL,
  httpVersion: "1.1",
  interceptors: [propagateApiKey],
});

export const elizaClient = createClient(ElizaService, elizaTransport);
export const authClient = createClient(AuthService, authTransport);
