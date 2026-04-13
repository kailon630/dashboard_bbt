// app/layout.tsx
import type { Metadata } from "next";
import { FilterProvider } from "@/contexts/FilterContext";
import { AuthProvider } from "@/contexts/AuthContext";
import "./globals.css";

export const metadata: Metadata = {
  title: "Dashboard de Viagens",
  description: "Dashboard para análise de despesas com viagens",
};

export default function RootLayout({
  children,
}: Readonly<{
  children: React.ReactNode;
}>) {
  return (
    <html lang="pt-BR">
      <body>
        {/* ✅ AuthProvider gerencia autenticação e token */}
        <AuthProvider>
          {/* ✅ FilterProvider gerencia filtros globais */}
          <FilterProvider>
            {children}
          </FilterProvider>
        </AuthProvider>
      </body>
    </html>
  );
}