import { useMutation } from "@tanstack/react-query";
import { getCheckConnectionMutationOptions } from "@/api/gen/api";
import { Notice } from "@/components/notice";
import { Button } from "@/components/ui/button";
import { m } from "@/paraglide/messages";

export function ConnectionCheck({
  service,
  enabled,
  label,
}: {
  service: "reader" | "mail" | "folder";
  enabled: boolean;
  label: string;
}) {
  const check = useMutation(getCheckConnectionMutationOptions());
  return (
    <div className="grid gap-2">
      <Button
        type="button"
        variant="outline"
        aria-label={label}
        aria-busy={check.isPending}
        disabled={!enabled || check.isPending}
        onClick={() => check.mutate({ service })}
      >
        {check.isPending ? m.connection_checking() : label}
      </Button>
      {!check.isPending && check.data ? (
        <Notice kind={check.data.ok ? "info" : "error"}>
          <p>
            {check.data.ok
              ? m.connection_success()
              : check.data.errorCode === "timeout"
                ? m.connection_timeout()
                : m.connection_failed()}
          </p>
          <p>{m.connection_duration({ duration: String(check.data.durationMs) })}</p>
        </Notice>
      ) : null}
      {check.isError ? <Notice kind="error">{m.connection_failed()}</Notice> : null}
    </div>
  );
}
