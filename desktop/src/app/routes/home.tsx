import { Navigate } from "react-router";
import { useSession } from "@/features/auth/session";
import { RegistrationPage } from "@/features/registration";

export function HomePage() {
  const { session } = useSession();
  if (session) {
    return <Navigate replace to="/chats" />;
  }
  return <RegistrationPage />;
}

// Necessary for react router to lazy load.
export const Component = HomePage;
