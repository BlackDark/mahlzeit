import { AlertTriangleIcon, InfoIcon, OctagonXIcon } from "lucide-react";
import type * as React from "react";
import { Alert, AlertDescription, AlertTitle } from "@/components/ui/alert";

const notices = {
  info: { variant: "default", icon: InfoIcon },
  warning: { variant: "warning", icon: AlertTriangleIcon },
  error: { variant: "destructive", icon: OctagonXIcon },
} as const;

/** A message in the page flow; only errors interrupt screen readers. */
export function Notice({
  kind = "info",
  title,
  children,
  className,
}: {
  kind?: keyof typeof notices;
  title?: React.ReactNode;
  children?: React.ReactNode;
  className?: string;
}) {
  const { variant, icon: Icon } = notices[kind];
  return (
    <Alert variant={variant} role={kind === "error" ? "alert" : "status"} className={className}>
      <Icon />
      {title ? <AlertTitle>{title}</AlertTitle> : null}
      {children ? <AlertDescription>{children}</AlertDescription> : null}
    </Alert>
  );
}
