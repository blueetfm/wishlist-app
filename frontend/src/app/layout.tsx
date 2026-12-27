import type { Metadata } from "next";
import { Bodoni_Moda, Jost } from "next/font/google";
import "./globals.css";
import "./layout.css";
import { BasicPage } from "@/components/basic-page/basic-page";
import { AuthProvider } from "@/hooks/Auth";
import { UsernameGate } from "@/components/username-gate/username-gate";

// Display face: a high-contrast Didone, to echo the "wish list" wordmark in the logo.
const bodoniModa = Bodoni_Moda({
  subsets: ["latin"],
  style: ["normal", "italic"],
  variable: "--font-display",
});

// Body face: a clean geometric sans that sits quietly next to the Didone.
const jost = Jost({
  subsets: ["latin"],
  variable: "--font-body",
});

export const metadata: Metadata = {
  title: "Wishlist App",
  description: "blueetfm's personal wishlist app!",
};

export default function RootLayout({
  children,
}: Readonly<{
  children: React.ReactNode;
}>) {
  return (
    <html lang="en">
      <head>
        <script src="https://accounts.google.com/gsi/client" async></script>
      </head>
      <body className={`app-body ${bodoniModa.variable} ${jost.variable}`}>
        <AuthProvider>
          <BasicPage>
            <UsernameGate />
            {children}
          </BasicPage>
        </AuthProvider>
      </body>
    </html>
  );
}
