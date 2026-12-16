import { CircleCheck, Info, LoaderCircle, OctagonX, TriangleAlert } from "lucide-react";
import { Toaster as Sonner, type ToasterProps } from "sonner";

function Toaster(props: ToasterProps) {
  return <Sonner theme="dark" className="toaster group" position="bottom-right" closeButton
    icons={{ success: <CircleCheck className="size-4" />, info: <Info className="size-4" />,
      warning: <TriangleAlert className="size-4" />, error: <OctagonX className="size-4" />,
      loading: <LoaderCircle className="size-4 animate-spin" /> }}
    containerAriaLabel="Уведомления"
    toastOptions={{ closeButtonAriaLabel: "Закрыть уведомление", classNames: { toast: "velto-toast", description: "velto-toast-description", closeButton: "velto-toast-close" } }}
    {...props} />;
}
export { Toaster };
