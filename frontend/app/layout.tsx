import type { Metadata } from "next";
import "./globals.css";

export const metadata: Metadata = {
  title: "DeepLens AI Agent Platform",
  description: "Enterprise AI Agent platform powered by Eino and MCP",
};

export default function RootLayout({
  children,
}: Readonly<{
  children: React.ReactNode;
}>) {
  return (
    <html lang="zh-CN" suppressHydrationWarning>
      <body className="font-sans antialiased">{children}</body>
    </html>
  );
}
