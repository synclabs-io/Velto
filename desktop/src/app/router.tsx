import { createBrowserRouter, RouterProvider } from "react-router";

const router = createBrowserRouter([
  {
    path: "/",
    lazy: () => import("@/app/routes/home"),
  },
  {
    path: "*",
    lazy: () => import("@/app/routes/not-found"),
  },
  {
    path: "/chats",
    lazy: () => import("@/app/routes/chats"),
  },
]);

export default function AppRouter() {
  return <RouterProvider router={router} />;
}
