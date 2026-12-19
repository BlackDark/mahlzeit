import { useQuery } from "@tanstack/react-query";
import { createFileRoute, Link, useNavigate } from "@tanstack/react-router";
import { CheckCircle2Icon, FileTextIcon } from "lucide-react";
import { listMonthsOptions } from "@/api/gen/@tanstack/react-query.gen";
import type { MonthSummary, ReportRef } from "@/api/gen/types.gen";
import { Money, MonthStatusBadge, PageHeader } from "@/components/common";
import { EmptyState } from "@/components/empty-state";
import { HoverHint } from "@/components/explain";
import { Notice } from "@/components/notice";
import { Button } from "@/components/ui/button";
import { Card } from "@/components/ui/card";
import { NativeSelect, NativeSelectOption } from "@/components/ui/native-select";
import { Skeleton } from "@/components/ui/skeleton";
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@/components/ui/table";
import { ToggleGroup, ToggleGroupItem } from "@/components/ui/toggle-group";
import { useIsMobile } from "@/hooks/use-mobile";
import { errorText } from "@/lib/api";
import { formatDate, formatMonth } from "@/lib/format";
import { m } from "@/paraglide/messages";

type FilterStatus = "unpaid" | "paid" | "all";
type Search = { status?: FilterStatus; year?: string };

export const Route = createFileRoute("/_app/reports")({
  validateSearch: (s: Record<string, unknown>): Search => {
    const rawYear = typeof s.year === "number" ? String(s.year) : typeof s.year === "string" ? s.year : "";
    return {
      status: s.status === "unpaid" || s.status === "paid" || s.status === "all" ? s.status : undefined,
      year: /^\d{4}$/.test(rawYear) ? rawYear : undefined,
    };
  },
  component: Reports,
});

function Reports() {
  const search = Route.useSearch();
  const status: FilterStatus = search.status ?? "unpaid";
  const navigate = useNavigate({ from: Route.fullPath });
  const isMobile = useIsMobile();
  const q = useQuery(listMonthsOptions());
  const months = q.data ?? [];

  const years = Array.from(new Set(months.map((mo) => mo.month.slice(0, 4))))
    .sort()
    .reverse();
  const activeYear = search.year && years.includes(search.year) ? search.year : undefined;
  const inYear = activeYear ? months.filter((mo) => mo.month.startsWith(`${activeYear}-`)) : months;

  const unpaidCount = inYear.filter((mo) => mo.status !== "paid").length;
  const paidCount = inYear.filter((mo) => mo.status === "paid").length;
  const filtered = inYear.filter((mo) =>
    status === "unpaid" ? mo.status !== "paid" : status === "paid" ? mo.status === "paid" : true,
  );

  const filterItems: { value: FilterStatus; label: string }[] = [
    { value: "unpaid", label: `${m.reports_filter_unpaid()} (${unpaidCount})` },
    { value: "paid", label: `${m.reports_filter_paid()} (${paidCount})` },
    { value: "all", label: `${m.filter_all()} (${inYear.length})` },
  ];

  return (
    <>
      <PageHeader title={m.nav_reports()} description={m.reports_subtitle()} />
      {q.isPending ? (
        <Skeleton className="h-40" />
      ) : q.isLoadingError ? (
        <Notice kind="error">{errorText(q.error)}</Notice>
      ) : months.length === 0 ? (
        <EmptyState icon={FileTextIcon} title={m.reports_empty()} text={m.reports_empty_text()} />
      ) : (
        <>
          <div className="mb-4 flex flex-wrap items-center justify-between gap-3">
            <ToggleGroup
              aria-label={m.filter_status()}
              variant="outline"
              spacing={0}
              value={[status]}
              onValueChange={([value]) => {
                if (value === "unpaid" || value === "paid" || value === "all") {
                  navigate({
                    search: {
                      ...search,
                      status: value === "unpaid" ? undefined : value,
                    },
                  });
                }
              }}
            >
              {filterItems.map((item) => (
                <ToggleGroupItem
                  key={item.value}
                  value={item.value}
                  className="aria-pressed:bg-accent aria-pressed:text-accent-foreground"
                >
                  {item.label}
                </ToggleGroupItem>
              ))}
            </ToggleGroup>

            {years.length > 1 ? (
              <NativeSelect
                aria-label={m.reports_filter_year()}
                value={activeYear ?? ""}
                onChange={(e) => navigate({ search: { ...search, year: e.target.value || undefined } })}
                className="w-full sm:w-auto"
              >
                <NativeSelectOption value="">{m.reports_filter_all_years()}</NativeSelectOption>
                {years.map((y) => (
                  <NativeSelectOption key={y} value={y}>
                    {y}
                  </NativeSelectOption>
                ))}
              </NativeSelect>
            ) : null}
          </div>

          {filtered.length === 0 ? (
            status === "unpaid" ? (
              <EmptyState
                icon={CheckCircle2Icon}
                title={m.reports_empty_unpaid()}
                text={m.reports_empty_unpaid_text()}
                action={
                  <Button
                    variant="outline"
                    onClick={() => navigate({ search: { ...search, status: "paid" } })}
                  >
                    {m.reports_show_paid()}
                  </Button>
                }
              />
            ) : (
              <EmptyState
                icon={FileTextIcon}
                title={m.reports_empty_paid()}
                text={m.reports_empty_paid_text()}
              />
            )
          ) : isMobile ? (
            <ReportsCards months={filtered} />
          ) : (
            <ReportsTable months={filtered} />
          )}
        </>
      )}
    </>
  );
}

function ReportsTable({ months }: { months: MonthSummary[] }) {
  return (
    <Card className="overflow-hidden gap-0 p-0">
      <Table>
        <TableHeader>
          <TableRow className="bg-muted/40 hover:bg-muted/40">
            <TableHead className="px-4">{m.reports_col_month()}</TableHead>
            <TableHead className="px-4">{m.reports_col_status()}</TableHead>
            <TableHead className="px-4 text-right">{m.reports_col_payout()}</TableHead>
            <TableHead className="px-4">{m.reports_col_reports()}</TableHead>
          </TableRow>
        </TableHeader>
        <TableBody>
          {months.map((mo) => (
            <TableRow key={mo.month}>
              <TableCell className="px-4 py-3">
                <Link to="/month/$month" params={{ month: mo.month }} className="font-medium hover:underline">
                  {formatMonth(mo.month)}
                </Link>
              </TableCell>
              <TableCell className="px-4 py-3">
                <div className="flex items-center gap-2">
                  <MonthStatusBadge status={mo.status} />
                  {mo.paidOn ? (
                    <span className="text-xs text-muted-foreground tabular">{formatDate(mo.paidOn)}</span>
                  ) : null}
                </div>
              </TableCell>
              <TableCell className="px-4 py-3 text-right">
                <Money cents={mo.payout} strong />
              </TableCell>
              <TableCell className="px-4 py-3 whitespace-normal">
                {mo.reports.length ? (
                  <ReportLinks reports={mo.reports} />
                ) : (
                  <span className="text-muted-foreground">—</span>
                )}
              </TableCell>
            </TableRow>
          ))}
        </TableBody>
      </Table>
    </Card>
  );
}

function ReportsCards({ months }: { months: MonthSummary[] }) {
  return (
    <Card className="divide-y overflow-hidden gap-0 p-0">
      {months.map((mo) => (
        <div key={mo.month} className="grid gap-2 px-4 py-3">
          <div className="flex flex-wrap items-center justify-between gap-2">
            <Link to="/month/$month" params={{ month: mo.month }} className="font-medium hover:underline">
              {formatMonth(mo.month)}
            </Link>
            <span className="flex items-center gap-3">
              <Money cents={mo.payout} strong />
              <MonthStatusBadge status={mo.status} />
            </span>
          </div>
          {mo.paidOn ? (
            <p className="text-xs text-muted-foreground">{m.paid_on({ date: formatDate(mo.paidOn) })}</p>
          ) : null}
          {mo.reports.length ? <ReportLinks reports={mo.reports} /> : null}
        </div>
      ))}
    </Card>
  );
}

function ReportLinks({ reports }: { reports: ReportRef[] }) {
  return (
    <ul className="flex flex-wrap gap-2">
      {reports.map((r) => (
        <li key={r.id}>
          <HoverHint
            content={r.reopenReason}
            trigger={
              <a
                href={`/api/reports/${r.id}/pdf`}
                download
                className="inline-flex items-center gap-1.5 rounded-md border px-2.5 py-1 text-xs hover:bg-accent"
              >
                <FileTextIcon className="size-3.5" />
                {m.report_version({ version: String(r.version), date: formatDate(r.createdAt) })}
              </a>
            }
          />
        </li>
      ))}
    </ul>
  );
}
