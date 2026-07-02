import { createClient, type Interceptor } from "@connectrpc/connect";
import { createConnectTransport } from "@connectrpc/connect-web";
import { FrontendService } from "@/gen/playground/frontend/v1/frontend_pb";

// The browser hardcodes its API key — this is the only place the key is set on
// the client side. In a real app this would come from a login flow; here it
// stands in for "the signed-in user". Swap it to sk-alan or sk-grace to see a
// different identity flow through every service.
export const API_KEY = process.env.NEXT_PUBLIC_API_KEY ?? "sk-ada";

const attachApiKey: Interceptor = (next) => (req) => {
  req.header.set("authorization", API_KEY);
  return next(req);
};

// Same-origin: calls go to the Next.js BFF under /api, which speaks the
// FrontendService contract. The browser never talks to the Eliza or auth
// services directly.
const transport = createConnectTransport({
  baseUrl: "/api",
  interceptors: [attachApiKey],
});

export const frontendClient = createClient(FrontendService, transport);
