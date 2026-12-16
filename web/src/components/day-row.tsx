import { Link } from "@tanstack/react-router";
import type { Day, Month, Receipt } from "@/api/gen/types.gen";
import { Money, warningWhy } from "@/components/common";
import { DayMeal } from "@/components/day-meal";
import { ExplainPopover, HoverHint } from "@/components/explain";
import { Badge } from "@/components/ui/badge";
import { Field, Select } from "@/components/ui/input";
import { DayWarningNote } from "@/components/warnings";
import { countedCents, formatCents, formatDate, formatWeekday } from "@/lib/format";
import { cn } from "@/lib/utils";
import { m } from "@/paraglide/messages";

/** A meal day of the month with its receipts and the choice between them. */
export function DayRow({
  day: d,
  editable,
  receipts,
  busy,
  onSuccess,
  onChoose,
}: {
  day: Day;
  editable: boolean;
  receipts: Receipt[] | undefined;
  busy: boolean;
  onSuccess: (m: Month) => void;
  onChoose: (choice: string) => void;
}) {
  const ids = [...d.receiptIds, ...d.ignored].sort((a, b) => a - b);
  const notCountedCode = d.warnings.find((w) => w === "over_limit" || w === "not_working_day");

  return (
    <li className={cn("grid gap-1 px-4 py-3", !d.counted && "text-muted-foreground")}>
      <div className="flex items-center justify-between gap-3">
        <span className="font-medium">{formatWeekday(d.date)}</span>
        <span className="flex items-center gap-3">
          <Money cents={d.total} className="text-sm text-muted-foreground" />
          {d.counted ? (
            <Money cents={d.allowance} strong />
          ) : (
            <ExplainPopover title={m.not_counted()} text={notCountedCode && warningWhy(notCountedCode)}>
              <Badge variant="outline">{m.not_counted()}</Badge>
            </ExplainPopover>
          )}
        </span>
      </div>
      <div className="flex flex-wrap items-center gap-x-3 gap-y-1 text-xs text-muted-foreground">
        {ids.map((id) => (
          <HoverHint
            key={id}
            content={d.ignored.includes(id) && warningWhy("several_receipts")}
            trigger={
              <Link
                to="/receipts/$id"
                params={{ id: String(id) }}
                className={cn("max-w-full break-words underline", d.ignored.includes(id) && "line-through")}
              >
                {receiptLabel(id, receipts)}
              </Link>
            }
          />
        ))}
        {d.warnings
          .filter((w) => w !== "several_receipts")
          .map((w) => (
            <DayWarningNote key={w} code={w} day={d} />
          ))}
        <DayMeal day={d} editable={editable} onSuccess={onSuccess} />
      </div>
      {ids.length > 1 || d.selectedReceiptId ? (
        <DayReceiptSelection
          day={d}
          ids={ids}
          editable={editable}
          busy={busy}
          receipts={receipts}
          onChoose={onChoose}
        />
      ) : null}
    </li>
  );
}

function receiptLabel(id: number, receipts: Receipt[] | undefined): string {
  const receipt = receipts?.find((r) => r.id === id);
  return receipt
    ? `${receipt.number} · ${receipt.merchant || receipt.filename} · ${formatCents(countedCents(receipt))}`
    : m.receipt_n({ n: String(id) });
}

function DayReceiptSelection({
  day: d,
  ids,
  editable,
  busy,
  receipts,
  onChoose,
}: {
  day: Day;
  ids: number[];
  editable: boolean;
  busy: boolean;
  receipts: Receipt[] | undefined;
  onChoose: (choice: string) => void;
}) {
  return (
    <Field label={m.receipt_selection()} htmlFor={`receipt-choice-${d.date}`} className="mt-2">
      <Select
        id={`receipt-choice-${d.date}`}
        aria-label={m.receipt_selection_for_day({ date: formatDate(d.date) })}
        value={d.combined ? "combined" : String(d.selectedReceiptId ?? 0)}
        disabled={!editable || busy || !receipts}
        onChange={(e) => onChoose(e.target.value)}
      >
        <option value="0">{m.receipt_selection_auto()}</option>
        <option value="combined" disabled={ids.length < 2}>
          {m.combine()}
        </option>
        {ids.map((id) => (
          <option key={id} value={id}>
            {receiptLabel(id, receipts)}
          </option>
        ))}
      </Select>
      {d.combined ? <p className="text-xs text-warning">{m.combine_warning()}</p> : null}
    </Field>
  );
}
