import { type ReactNode, Suspense } from "react";
import { ErrorBoundary } from "react-error-boundary";
import { Toaster } from "@/components/ui/sonner";
import { TooltipProvider } from "@/components/ui/tooltip";
import { AuthProvider } from "@/features/auth/session";
import AppErrorPage from "@/features/errors/app-error";

export default function AppProvider({ children }: { children: ReactNode }) {
  return (
    <ErrorBoundary FallbackComponent={AppErrorPage}>
      <AuthProvider>
        <TooltipProvider>
          <Suspense
            fallback={
              <div className="app-loading" role="status">
                Открываем Velto…
              </div>
            }
          >
            {children}
          </Suspense>
        </TooltipProvider>
        <Toaster />
      </AuthProvider>
    </ErrorBoundary>
  );
}
