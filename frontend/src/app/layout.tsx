import type { Metadata } from "next";
import "./globals.css";

export const metadata: Metadata = {
  title: "Eliza — Connect playground",
  description: "A real, LLM-backed Eliza wired together with Connect RPC across Go, Python, and TypeScript.",
};

export default function RootLayout({ children }: { children: React.ReactNode }) {
  return (
    <html lang="en">
      <body className="min-h-full bg-neutral-950 text-neutral-100 antialiased">
        {children}
      </body>
    </html>
  );
}
