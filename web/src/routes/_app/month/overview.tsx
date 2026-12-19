import { useQuery } from "@tanstack/react-query";
import { createFileRoute, Link, useNavigate } from "@tanstack/react-router";
import { ChevronLeftIcon, ChevronRightIcon } from "lucide-react";
import { listMonthsOptions } from "@/api/gen/@tanstack/react-query.gen";
import type { MonthSummary } from "@/api/gen/types.gen";
import { Money, MonthStatusBadge, PageHeader } from "@/components/common";
import { Notice } from "@/components/notice";
import { Button } from "@/components/ui/button";
import { Progress } from "@/components/ui/progress";
import { Skeleton } from "@/components/ui/skeleton";
import { errorText } from "@/lib/api";
import { currentMonth, formatDate, formatMonthName } from "@/lib/format";
import { cn } from "@/lib/utils";
import { m } from "@/paraglide/messages";

type Search = { year?: number };

const MIN_YEAR = 2000;
const MAX_YEAR = 2100;

export const Route = createFileRoute("/_app/month/overview")({
  validateSearch: (s: Record<string, unknown>): Search => {
    const raw = typeof s.year === "number" ? s.year : typeof s.year === "string" ? Number(s.year) : NaN;
    return { year: Number.isInteger(raw) && raw >= MIN_YEAR && raw <= MAX_YEAR ? raw : undefined };
  },
  component: MonthOverviewPage,
});

function MonthOverviewPage() {
  const { year: searchYear } = Route.useSearch();
  const current = currentMonth();
  const year = searchYear ?? Number(current.slice(0, 4));
  const navigate = useNavigate({ from: Route.fullPath });
  const q = useQuery(listMonthsOptions());

  const byMonth = new Map<string, MonthSummary>();
  for (const mo of q.data ?? []) byMonth.set(mo.month, mo);

  const months = Array.from({ length: 12 }, (_, i) => `${year}-${String(i + 1).padStart(2, "0")}`);
  const yearRows = months.map((ym) => byMonth.get(ym)).filter((mo): mo is MonthSummary => mo !== undefined);
  const yearTotal = yearRows.reduce((sum, mo) => sum + mo.payout, 0);
  const paidCount = yearRows.filter((mo) => mo.status === "paid").length;

  return (
    <>
      <PageHeader
        title={m.month_overview()}
        description={m.month_overview_subtitle()}
        actions={
          <div className="flex items-center gap-1">
            <Button
              variant="ghost"
              size="icon"
              aria-label={m.year_previous()}
              disabled={year <= MIN_YEAR}
              onClick={() => navigate({ search: { year: year - 1 } })}
            >
              <ChevronLeftIcon />
            </Button>
            <span className="min-w-16 text-center font-medium tabular">{year}</span>
            <Button
              variant="ghost"
              size="icon"
              aria-label={m.year_next()}
              disabled={year >= MAX_YEAR}
              onClick={() => navigate({ search: { year: year + 1 } })}
            >
              <ChevronRightIcon />
            </Button>
          </div>
        }
      />

      {q.isPending ? (
        <div className="grid grid-cols-2 gap-3 sm:grid-cols-3 lg:grid-cols-4">
          {months.map((ym) => (
            <Skeleton key={ym} className="h-32 rounded-xl" />
          ))}
        </div>
      ) : q.isLoadingError ? (
        <Notice kind="error">{errorText(q.error)}</Notice>
      ) : (
        <div className="grid gap-4">
          {yearRows.length > 0 ? (
            <div className="flex flex-wrap items-baseline justify-between gap-2 text-sm text-muted-foreground">
              <span>
                {m.year_total()}: <Money cents={yearTotal} strong className="text-foreground" />
              </span>
              <span className="tabular">{m.year_paid_count({ count: String(paidCount) })}</span>
            </div>
          ) : null}

          <div className="grid grid-cols-2 gap-3 sm:grid-cols-3 lg:grid-cols-4">
            {months.map((ym) => (
              <MonthCard key={ym} ym={ym} summary={byMonth.get(ym)} isCurrent={ym === current} />
            ))}
          </div>
        </div>
      )}
    </>
  );
}

function MonthCard({
  ym,
  summary,
  isCurrent,
}: {
  ym: string;
  summary: MonthSummary | undefined;
  isCurrent: boolean;
}) {
  if (!summary) {
    return (
      <Link
        to="/month/$month"
        params={{ month: ym }}
        className={cn(
          "flex min-h-32 flex-col justify-between rounded-xl border bg-card/40 p-4 text-muted-foreground transition-colors hover:bg-accent/40 focus-visible:outline-none focus-visible:ring-[3px] focus-visible:ring-ring/50",
          isCurrent && "border-primary/60 text-foreground",
        )}
      >
        <span className="font-medium">{formatMonthName(ym)}</span>
        <span className="text-xs text-muted-foreground">{m.month_card_empty()}</span>
      </Link>
    );
  }

  const limit = summary.proveDays ? summary.workingDays : summary.dayLimit;
  const latest = summary.reports[0];

  return (
    <Link
      to="/month/$month"
      params={{ month: ym }}
      className={cn(
        "flex min-h-32 flex-col justify-between gap-3 rounded-xl border bg-card p-4 transition-colors hover:bg-accent/40 focus-visible:outline-none focus-visible:ring-[3px] focus-visible:ring-ring/50",
        isCurrent && "border-primary/60",
      )}
    >
      <div className="flex items-center justify-between gap-2">
        <span className="truncate font-medium">{formatMonthName(ym)}</span>
        <MonthStatusBadge status={summary.status} />
      </div>

      <Money cents={summary.payout} strong className="text-lg" />

      <div className="grid gap-1.5">
        <Progress
          aria-label={formatMonthName(ym)}
          value={Math.min(summary.days, limit)}
          max={Math.max(1, limit)}
          className={cn(
            "**:data-[slot=progress-track]:h-1.5",
            summary.status === "paid" && "**:data-[slot=progress-indicator]:bg-success",
          )}
        />
        <div className="flex items-center justify-between gap-2 text-xs text-muted-foreground tabular">
          <span>{m.month_card_days({ days: String(summary.days), limit: String(limit) })}</span>
          {summary.pending > 0 ? (
            <span className="font-medium text-warning">
              {m.month_card_pending({ count: String(summary.pending) })}
            </span>
          ) : summary.status === "paid" && summary.paidOn ? (
            <span>{formatDate(summary.paidOn, { day: "2-digit", month: "2-digit", year: undefined })}</span>
          ) : latest ? (
            <span>v{latest.version} PDF</span>
          ) : null}
        </div>
      </div>
    </Link>
  );
}
