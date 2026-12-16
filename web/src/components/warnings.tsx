import { useQuery } from "@tanstack/react-query";
import { AlertTriangleIcon } from "lucide-react";
import type * as React from "react";
import { getMonthOptions } from "@/api/gen/@tanstack/react-query.gen";
import type { Day, Receipt } from "@/api/gen/types.gen";
import { extractionText, warningText, warningWhy } from "@/components/common";
import { ExplainPopover, HoverHint } from "@/components/explain";
import { Alert } from "@/components/ui/misc";
import { m } from "@/paraglide/messages";

const dayWarningText = (code: string, day: Day): string =>
  code === "holiday" && day.holiday ? day.holiday : warningText(code);

function WarningLabel({ text, ...props }: { text: string } & React.ComponentProps<"span">) {
  return (
    <span className="inline-flex items-center gap-1 text-xs text-foreground" {...props}>
      <AlertTriangleIcon className="size-3 shrink-0 text-warning" />
      {text}
    </span>
  );
}

/** A warning of a meal day that explains itself on hover and tap. */
export function DayWarningNote({ code, day }: { code: string; day: Day }) {
  const text = dayWarningText(code, day);
  return (
    <ExplainPopover title={text} text={warningWhy(code)}>
      <WarningLabel text={text} />
    </ExplainPopover>
  );
}

/** The warnings of a receipt in a list row. */
export function ReceiptWarningNotes({ receipt: r }: { receipt: Receipt }) {
  if (!r.warnings.length) return null;
  return (
    <span className="flex flex-wrap items-center gap-x-3 gap-y-0.5">
      {r.warnings.map((w) => (
        <HoverHint key={w} content={warningWhy(w)} trigger={<WarningLabel text={warningText(w)} />} />
      ))}
    </span>
  );
}

/** The reading state in a list row; a failed reading names its reason on hover. */
export function ExtractionNote({ receipt: r }: { receipt: Receipt }) {
  return (
    <HoverHint
      content={r.extraction === "failed" ? r.extracted.error : undefined}
      trigger={<span>{extractionText(r.extraction)}</span>}
    />
  );
}

/** All warnings of an opened receipt with their reasons, including those of its meal day. */
export function ReceiptWarningsAlert({ receipt: r }: { receipt: Receipt }) {
  const month = useQuery({
    ...getMonthOptions({ path: { month: r.date.slice(0, 7) } }),
    enabled: r.status === "checked" && r.date !== "",
  });
  const day = r.status === "checked" ? month.data?.result.days.find((d) => d.date === r.date) : undefined;
  const dayWarnings = (day?.warnings ?? []).filter(
    (w) => w !== "several_receipts" || day?.ignored.includes(r.id),
  );
  const warnings = [
    ...r.warnings.map((code) => ({ code, text: warningText(code) })),
    ...(day ? dayWarnings.map((code) => ({ code, text: dayWarningText(code, day) })) : []),
  ];
  return (
    <>
      {warnings.length ? (
        <Alert variant="warning" className="mb-4">
          <ul className="grid gap-2">
            {warnings.map(({ code, text }) => (
              <li key={code}>
                <span className="font-medium text-foreground">{text}</span>
                <p>{warningWhy(code)}</p>
              </li>
            ))}
          </ul>
        </Alert>
      ) : null}
      {month.isError ? (
        <Alert variant="error" className="mb-4">
          {m.day_warnings_failed()}
        </Alert>
      ) : null}
    </>
  );
}
