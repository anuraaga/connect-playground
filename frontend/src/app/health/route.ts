// A plain HTTP 200 health check, served by the same Next.js app that hosts the
// UI and the Connect BFF — no special health protocol needed.
export function GET() {
  return new Response("OK");
}
