import type { Metadata } from "next";
import { Geist_Mono, Manrope } from "next/font/google";
import Script from "next/script";

import Providers from "@/app/providers";
import "@/styles/globals.css";

const manrope = Manrope({
  variable: "--font-manrope",
  subsets: ["latin"],
  display: "swap",
  weight: ["400", "500", "600", "700"],
  fallback: ["Helvetica", "Arial", "sans-serif"],
});

const geistMono = Geist_Mono({
  variable: "--font-geist-mono",
  subsets: ["latin"],
});

export const metadata: Metadata = {
  title: "TradieConnect",
  description: "Guided marketplace connecting customers with tradies.",
};

export default function RootLayout({
  children,
}: Readonly<{
  children: React.ReactNode;
}>) {
  return (
    <html lang="en" suppressHydrationWarning>
      <body className={`${manrope.variable} ${geistMono.variable} subpixel-antialiased`}>
        <Script id="theme-init" strategy="beforeInteractive">
          {`(() => {
            try {
              const storageKey = "tradieconnect.theme";
              const saved = localStorage.getItem(storageKey);
              const media = window.matchMedia("(prefers-color-scheme: dark)");
              const resolved = saved === "light" || saved === "dark" || saved === "system" ? saved : "system";
              const shouldUseDark = resolved === "dark" || (resolved === "system" && media.matches);
              document.documentElement.classList.toggle("dark", shouldUseDark);
            } catch {}
          })();`}
        </Script>
        <Providers>{children}</Providers>
      </body>
    </html>
  );
}
