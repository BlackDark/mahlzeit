import { useQuery } from "@tanstack/react-query";
import { createFileRoute, Link, useNavigate } from "@tanstack/react-router";
import { ChevronRightIcon, FolderIcon, MailIcon, ReceiptIcon } from "lucide-react";
import { listReceiptsOptions } from "@/api/gen/@tanstack/react-query.gen";
import type { ListReceiptsData } from "@/api/gen/types.gen";
import {
  extractionText,
  isExtractionActive,
  Money,
  PageHeader,
  ReceiptStatusBadge,
} from "@/components/common";
import { EmptyState } from "@/components/empty-state";
import { MonthSwitcher } from "@/components/month-switcher";
import { Notice } from "@/components/notice";
import { ReceiptCapture } from "@/components/receipt-capture";
import { Card } from "@/components/ui/card";
import { Checkbox } from "@/components/ui/checkbox";
import { Label } from "@/components/ui/label";
import { NativeSelect, NativeSelectOption } from "@/components/ui/native-select";
import { Skeleton } from "@/components/ui/skeleton";
import { ToggleGroup, ToggleGroupItem } from "@/components/ui/toggle-group";
import { ExtractionNote, ReceiptWarningNotes } from "@/components/warnings";
import { errorText } from "@/lib/api";
import { countedCents, currentMonth, formatWeekday } from "@/lib/format";
import { m } from "@/paraglide/messages";

type Status = "" | "pending" | "checked" | "undated";
// Derived from the generated API type: a new enum value breaks the Record below until it has a label.
type Query = NonNullable<ListReceiptsData["query"]>;
type Reading = Exclude<Query["reading"], "" | undefined>;
type Source = Exclude<Query["source"], "" | undefined>;
type Search = { month?: string; status?: Status; reading?: Reading; source?: Source; warnings?: true };

export const Route = createFileRoute("/_app/receipts/")({
  validateSearch: (s: Record<string, unknown>): Search => ({
    month: typeof s.month === "string" && /^\d{4}-\d{2}$/.test(s.month) ? s.month : undefined,
    status: s.status === "pending" || s.status === "checked" || s.status === "undated" ? s.status : undefined,
    reading: readings.find((v) => v === s.reading),
    source: sources.find((v) => v === s.source),
    warnings: s.warnings === true || s.warnings === "true" ? true : undefined,
  }),
  component: Receipts,
});

const filters: { value: Status; label: () => string }[] = [
  { value: "", label: m.filter_all },
  { value: "pending", label: m.receipt_status_pending },
  { value: "checked", label: m.receipt_status_checked },
  { value: "undated", label: m.filter_undated },
];

const readingLabels: Record<Reading, () => string> = {
  done: m.filter_reading_done,
  failed: m.filter_reading_failed,
  off: m.filter_reading_off,
  active: m.filter_reading_active,
};
const sourceLabels: Record<Source, () => string> = {
  upload: m.filter_source_upload,
  mail: m.filter_source_mail,
  folder: m.filter_source_folder,
  data: m.filter_source_data,
};

const readings = Object.keys(readingLabels) as Reading[];
const sources = Object.keys(sourceLabels) as Source[];

function Receipts() {
  const search = Route.useSearch();
  const month = search.month ?? currentMonth();
  const status = search.status ?? "";
  const navigate = useNavigate({ from: Route.fullPath });
  const q = useQuery({
    ...listReceiptsOptions({
      // "undated" is a view, not an API status: it maps to undated=true. The filters apply in both views.
      query: {
        ...(status === "undated" ? { undated: true } : { month, status }),
        reading: search.reading,
        source: search.source,
        warnings: search.warnings,
      },
    }),
    refetchInterval: (q) => (q.state.data?.some((r) => isExtractionActive(r.extraction)) ? 2000 : false),
  });
  const receipts = q.data ?? [];

  return (
    <>
      <PageHeader title={m.nav_receipts()} actions={<ReceiptCapture variant="outline" />} />
      <div className="mb-4 flex flex-wrap items-center justify-between gap-3">
        {status === "undated" ? (
          <p className="text-sm text-muted-foreground">{m.undated_hint()}</p>
        ) : (
          <MonthSwitcher month={month} onChange={(mo) => navigate({ search: { ...search, month: mo } })} />
        )}
        <ToggleGroup
          aria-label={m.filter_status()}
          variant="outline"
          spacing={0}
          value={[status || "all"]}
          onValueChange={([value]) => {
            const next = filters.find((f) => (f.value || "all") === value);
            if (next) navigate({ search: { ...search, status: next.value || undefined } });
          }}
        >
          {filters.map((f) => (
            <ToggleGroupItem
              key={f.value}
              value={f.value || "all"}
              className="aria-pressed:bg-accent aria-pressed:text-accent-foreground"
            >
              {f.label()}
            </ToggleGroupItem>
          ))}
        </ToggleGroup>
      </div>
      <div className="mb-4 grid grid-cols-2 items-center gap-3 sm:flex sm:flex-wrap">
        <NativeSelect
          aria-label={m.filter_reading()}
          value={search.reading ?? ""}
          onChange={(e) =>
            navigate({ search: { ...search, reading: readings.find((v) => v === e.target.value) } })
          }
          className="w-full sm:w-auto"
        >
          <NativeSelectOption value="">
            {m.filter_reading()}: {m.filter_all()}
          </NativeSelectOption>
          {readings.map((v) => (
            <NativeSelectOption key={v} value={v}>
              {readingLabels[v]()}
            </NativeSelectOption>
          ))}
        </NativeSelect>
        <NativeSelect
          aria-label={m.filter_source()}
          value={search.source ?? ""}
          onChange={(e) =>
            navigate({ search: { ...search, source: sources.find((v) => v === e.target.value) } })
          }
          className="w-full sm:w-auto"
        >
          <NativeSelectOption value="">
            {m.filter_source()}: {m.filter_all()}
          </NativeSelectOption>
          {sources.map((v) => (
            <NativeSelectOption key={v} value={v}>
              {sourceLabels[v]()}
            </NativeSelectOption>
          ))}
        </NativeSelect>
        <Label className="col-span-2 font-normal">
          <Checkbox
            checked={search.warnings === true}
            onCheckedChange={(checked) => navigate({ search: { ...search, warnings: checked || undefined } })}
          />
          {m.filter_warnings()}
        </Label>
      </div>
      {q.isPending ? (
        <Skeleton className="h-40" />
      ) : q.isLoadingError ? (
        <Notice kind="error">{errorText(q.error)}</Notice>
      ) : receipts.length === 0 ? (
        <EmptyState
          icon={ReceiptIcon}
          title={m.receipts_empty()}
          text={status === "undated" ? m.receipts_empty_undated_text() : m.receipts_empty_text()}
        />
      ) : (
        <Card
          // Bounded so header, month switcher and filter stay in view; focusable for keyboard scrolling.
          tabIndex={0}
          role="region"
          aria-label={m.nav_receipts()}
          className="max-h-[max(16rem,calc(100dvh-20rem))] gap-0 divide-y overflow-y-auto p-0 outline-none focus-visible:ring-[3px] focus-visible:ring-ring/50"
        >
          {receipts.map((r) => (
            <Link
              key={r.id}
              to="/receipts/$id"
              params={{ id: String(r.id) }}
              className="flex items-center gap-3 px-4 py-3 hover:bg-accent/60"
            >
              <img
                src={`/api/receipts/${r.id}/preview`}
                alt=""
                className="size-12 shrink-0 rounded border object-cover"
              />
              <span className="grid min-w-0 flex-1 gap-0.5">
                <span className="flex items-center gap-2 truncate text-sm font-medium">
                  {r.source === "mail" ? (
                    <MailIcon className="size-3.5 shrink-0 text-muted-foreground" />
                  ) : r.source === "folder" ? (
                    <FolderIcon className="size-3.5 shrink-0 text-muted-foreground" />
                  ) : null}
                  {r.merchant || r.filename}
                </span>
                <span className="text-xs text-muted-foreground">
                  {r.date ? formatWeekday(r.date) : m.no_date()}
                  {r.number ? ` · ${r.number}` : ""}
                  {extractionText(r.extraction) ? (
                    <>
                      {" · "}
                      <ExtractionNote receipt={r} />
                    </>
                  ) : null}
                </span>
                <ReceiptWarningNotes receipt={r} />
              </span>
              <span className="grid justify-items-end gap-1">
                {r.total ? <Money cents={countedCents(r)} className="text-sm font-medium" /> : null}
                <ReceiptStatusBadge status={r.status} inLink />
              </span>
              <ChevronRightIcon className="size-4 shrink-0 text-muted-foreground" />
            </Link>
          ))}
        </Card>
      )}
    </>
  );
}
