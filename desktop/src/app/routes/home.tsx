import { RegistrationPage } from "@/features/registration";

export function HomePage() {
  return <RegistrationPage />;
}

// Necessary for react router to lazy load.
export const Component = HomePage;
