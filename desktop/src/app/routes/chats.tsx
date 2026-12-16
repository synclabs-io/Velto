import { Navigate } from "react-router";
import { useSession } from "@/features/auth/session";
import { ChatsPage } from "@/features/chats";

export function Component() {
  const { session } = useSession();
  return session ? <ChatsPage /> : <Navigate replace to="/" />;
}
