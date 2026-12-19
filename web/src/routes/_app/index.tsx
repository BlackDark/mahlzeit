import { useQuery } from "@tanstack/react-query";
import { createFileRoute, Link } from "@tanstack/react-router";
import { ChevronRightIcon, ReceiptIcon } from "lucide-react";
import { getMonthOptions, listReceiptsOptions } from "@/api/gen/@tanstack/react-query.gen";
import {
  extractionText,
  isExtractionActive,
  Money,
  MonthStatusBadge,
  PageHeader,
  Row,
  warningText,
} from "@/components/common";
import { EmptyState } from "@/components/empty-state";
import { Notice } from "@/components/notice";
import { ReceiptCapture } from "@/components/receipt-capture";
import { Card, CardAction, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import { Progress } from "@/components/ui/progress";
import { Skeleton } from "@/components/ui/skeleton";
import { ExtractionNote, ReceiptWarningNotes } from "@/components/warnings";
import { errorText } from "@/lib/api";
import { countedCents, currentMonth, formatDate, formatMonth } from "@/lib/format";
import { m } from "@/paraglide/messages";

export const Route = createFileRoute("/_app/")({ component: Start });

function Start() {
  const month = currentMonth();
  const monthQ = useQuery(getMonthOptions({ path: { month } }));
  const pendingQ = useQuery({
    ...listReceiptsOptions({ query: { status: "pending" } }),
    refetchInterval: (q) => (q.state.data?.some((r) => isExtractionActive(r.extraction)) ? 2000 : false),
  });
  const mo = monthQ.data;
  const pending = pendingQ.data ?? [];
  const t = mo?.result.totals;
  const proven = mo?.result.proveDays ?? false;
  const limit = (proven ? t?.workingDays : mo?.result.dayLimit) ?? 15;
  const days = t?.days ?? 0;

  return (
    <>
      <PageHeader title={formatMonth(month)} description={m.start_subtitle()} actions={<ReceiptCapture />} />
      <div className="grid gap-4 md:grid-cols-2">
        <Card>
          <CardHeader>
            <CardTitle>{m.start_progress()}</CardTitle>
            <CardAction>{mo ? <MonthStatusBadge status={mo.status} /> : null}</CardAction>
          </CardHeader>
          <CardContent className="grid gap-3">
            {monthQ.isPending ? (
              <Skeleton className="h-24" />
            ) : monthQ.isLoadingError ? (
              <Notice kind="error">{errorText(monthQ.error)}</Notice>
            ) : (
              <>
                <div className="flex items-baseline gap-2">
                  <span className="text-4xl font-semibold tabular">{days}</span>
                  <span className="text-muted-foreground">
                    {proven
                      ? m.start_of_working_days({ count: String(limit) })
                      : m.start_of_days({ limit: String(limit) })}
                  </span>
                </div>
                <Progress
                  aria-label={m.start_progress()}
                  value={Math.min(days, limit)}
                  max={Math.max(1, limit)}
                  className="**:data-[slot=progress-track]:h-2"
                />
                <Row label={m.payout()} strong>
                  <Money cents={t?.allowance} />
                </Row>
                <Row label={m.tax_free()}>
                  <Money cents={t?.taxFree} />
                </Row>
                <Row label={m.taxable()}>
                  <Money cents={t?.taxable} />
                </Row>
                {mo?.blockers.includes("values_missing") ? (
                  <Notice kind="warning">{warningText("values_missing")}</Notice>
                ) : null}
                <Link to="/month/$month" params={{ month }} className="text-sm font-medium text-primary">
                  {m.start_open_month()}
                </Link>
              </>
            )}
          </CardContent>
        </Card>

        <Card>
          <CardHeader>
            <CardTitle>{m.start_to_check({ count: String(pending.length) })}</CardTitle>
          </CardHeader>
          <CardContent>
            {pendingQ.isPending ? (
              <Skeleton className="h-24" />
            ) : pendingQ.isLoadingError ? (
              <Notice kind="error">{errorText(pendingQ.error)}</Notice>
            ) : pending.length === 0 ? (
              <EmptyState
                icon={ReceiptIcon}
                title={m.start_nothing_to_check()}
                text={m.start_nothing_to_check_text()}
              />
            ) : (
              <div className="grid gap-3">
                <ul
                  aria-label={m.start_to_check({ count: String(pending.length) })}
                  className="-mx-2 grid rounded-lg"
                >
                  {pending.slice(0, 6).map((r) => (
                    <li key={r.id}>
                      <Link
                        to="/receipts/$id"
                        params={{ id: String(r.id) }}
                        className="flex items-center gap-3 rounded-lg px-2 py-2 hover:bg-accent"
                      >
                        <img
                          src={`/api/receipts/${r.id}/preview`}
                          alt=""
                          className="size-10 shrink-0 rounded border object-cover"
                        />
                        <span className="grid min-w-0 flex-1">
                          <span className="truncate text-sm font-medium">{r.merchant || r.filename}</span>
                          <span className="text-xs text-muted-foreground">
                            {extractionText(r.extraction) ? (
                              <ExtractionNote receipt={r} />
                            ) : (
                              formatDate(r.date) || m.no_date()
                            )}
                          </span>
                          <ReceiptWarningNotes receipt={r} />
                        </span>
                        {r.total ? <Money cents={countedCents(r)} className="text-sm" /> : null}
                        <ChevronRightIcon className="size-4 text-muted-foreground" />
                      </Link>
                    </li>
                  ))}
                </ul>
                {pending.length > 6 ? (
                  <Link
                    to="/receipts"
                    search={{ month: "all", status: "pending" }}
                    className="text-sm font-medium text-primary hover:underline"
                  >
                    {m.start_show_all_pending({ count: String(pending.length) })}
                  </Link>
                ) : null}
              </div>
            )}
          </CardContent>
        </Card>
      </div>
    </>
  );
}
