import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { createFileRoute, Link, useNavigate } from "@tanstack/react-router";
import { DownloadIcon, LayoutGridIcon, LockIcon, RotateCcwIcon } from "lucide-react";
import { useState } from "react";
import {
  getCloseMonthMutationOptions,
  getCombineDayMutationOptions,
  getGetMonthQueryOptions,
  getListReceiptsQueryOptions,
  getReopenMonthMutationOptions,
  getSelectDayReceiptMutationOptions,
  getSetMonthPaidMutationOptions,
} from "@/api/gen/api";
import type { Month } from "@/api/gen/model";
import { Money, MonthStatusBadge, PageHeader, Row, taxModelText, warningText } from "@/components/common";
import { DayRow } from "@/components/day-row";
import { EmptyState } from "@/components/empty-state";
import { FormField } from "@/components/form-field";
import { MonthSwitcher } from "@/components/month-switcher";
import { Notice } from "@/components/notice";
import { Button, buttonVariants } from "@/components/ui/button";
import { Card, CardAction, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import { Dialog, DialogContent, DialogDescription, DialogHeader, DialogTitle } from "@/components/ui/dialog";
import { Input } from "@/components/ui/input";
import { Skeleton } from "@/components/ui/skeleton";
import { ProveDaysToggle, WorkingDayCalendar } from "@/components/working-days";
import { formatDate, formatMonth, todayISO } from "@/lib/format";
import { m } from "@/paraglide/messages";

export const Route = createFileRoute("/_app/month/$month")({
  params: {
    parse: (p) => {
      if (!/^\d{4}-\d{2}$/.test(p.month)) throw new Error("invalid month");
      return { month: p.month };
    },
  },
  component: MonthPage,
});

function MonthPage() {
  const { month } = Route.useParams();
  const navigate = useNavigate();
  const q = useQuery(getGetMonthQueryOptions(month));
  const mo = q.data;
  return (
    <>
      <PageHeader
        title={formatMonth(month)}
        description={mo ? taxModelText(mo.result.model) : undefined}
        actions={
          <div className="flex flex-wrap items-center gap-2">
            <MonthSwitcher
              month={month}
              onChange={(next) => navigate({ to: "/month/$month", params: { month: next } })}
            />
            <Link
              to="/month/overview"
              search={{ year: Number(month.slice(0, 4)) }}
              className={buttonVariants({ variant: "outline", size: "sm" })}
            >
              <LayoutGridIcon />
              {m.month_overview()}
            </Link>
          </div>
        }
      />
      {q.isPending || !mo ? <Skeleton className="h-96" /> : <MonthView month={mo} />}
    </>
  );
}

function MonthView({ month: mo }: { month: Month }) {
  const qc = useQueryClient();
  const onSuccess = (data: Month) => {
    qc.setQueryData(getGetMonthQueryOptions(mo.month).queryKey, data);
    qc.invalidateQueries({ queryKey: ["listMonths"] });
    qc.invalidateQueries({ queryKey: ["listReceipts"] });
  };
  const close = useMutation({ ...getCloseMonthMutationOptions(), onSuccess });
  const combine = useMutation({ ...getCombineDayMutationOptions(), onSuccess });
  const select = useMutation({ ...getSelectDayReceiptMutationOptions(), onSuccess });
  const receipts = useQuery(getListReceiptsQueryOptions({ month: mo.month, status: "checked" }));
  const choosing = combine.isPending || select.isPending || close.isPending;
  const t = mo.result.totals;
  const open = mo.status === "open";
  const latest = mo.reports[0];
  const blockers = mo.blockers.filter((b) => b !== "pending_receipts");

  return (
    <div className="grid gap-4">
      {mo.reopenReason ? (
        <Notice kind="info" title={m.month_reopened()}>
          {mo.reopenReason}
        </Notice>
      ) : null}
      {mo.pending > 0 ? (
        <Notice kind="warning" title={m.month_pending({ count: String(mo.pending) })}>
          <Link
            to="/receipts"
            search={{ month: mo.month, status: "pending" }}
            className="text-primary underline"
          >
            {m.month_pending_link()}
          </Link>
        </Notice>
      ) : null}
      {mo.undated > 0 ? (
        <Notice kind="warning" title={m.month_undated({ count: String(mo.undated) })}>
          <Link to="/receipts" search={{ status: "undated" }} className="text-primary underline">
            {m.month_undated_link()}
          </Link>
        </Notice>
      ) : null}
      {blockers.map((b) => (
        <Notice key={b} kind="warning">
          {warningText(b)}
        </Notice>
      ))}

      <div className="grid items-start gap-4 md:grid-cols-[minmax(0,1fr)_20rem]">
        <div className="grid min-w-0 gap-4">
          <Card className="overflow-hidden p-0">
            {mo.result.days.length === 0 ? (
              <div className="p-4">
                <EmptyState icon={LockIcon} title={m.month_no_days()} text={m.month_no_days_text()} />
              </div>
            ) : (
              <ul className="divide-y">
                {mo.result.days.map((d) => (
                  <DayRow
                    key={d.date}
                    day={d}
                    editable={open}
                    receipts={receipts.data}
                    busy={choosing}
                    onSuccess={onSuccess}
                    onChoose={(choice) => {
                      if (choice === "combined") combine.mutate({ data: { date: d.date, combined: true } });
                      else select.mutate({ data: { date: d.date, receiptId: Number(choice) } });
                    }}
                  />
                ))}
              </ul>
            )}
          </Card>
          {mo.result.proveDays ? <WorkingDayCalendar month={mo} onSuccess={onSuccess} /> : null}
        </div>

        <div className="grid content-start gap-4">
          <Card>
            <CardHeader>
              <CardTitle>{m.summary()}</CardTitle>
              <CardAction>
                <MonthStatusBadge status={mo.status} />
              </CardAction>
            </CardHeader>
            <CardContent>
              <Row label={m.counted_days()}>
                {mo.result.proveDays
                  ? m.working_days_count({ days: String(t.days), working: String(t.workingDays) })
                  : `${t.days} / ${mo.result.dayLimit}`}
              </Row>
              <Row label={m.receipts_total()}>
                <Money cents={t.receipts} />
              </Row>
              <Row label={m.tax_free()}>
                <Money cents={t.taxFree} />
              </Row>
              <Row label={m.taxable()}>
                <Money cents={t.taxable} />
              </Row>
              <Row label={m.payout()} strong>
                <Money cents={t.allowance} />
              </Row>
              {mo.result.model === "A" ? (
                <div className="mt-2 border-t pt-2">
                  <Row label={m.flat_tax()}>
                    <Money cents={t.flatTax} />
                  </Row>
                  <Row label={m.soli()}>
                    <Money cents={t.soli} />
                  </Row>
                  <Row label={m.church_tax()}>
                    <Money cents={t.churchTax} />
                  </Row>
                  <Row label={m.company_tax()} strong>
                    <Money cents={t.companyTax} />
                  </Row>
                </div>
              ) : null}
            </CardContent>
          </Card>

          <Card>
            <CardContent className="grid gap-3">
              {open || mo.result.proveDays ? <ProveDaysToggle month={mo} onSuccess={onSuccess} /> : null}
              {open ? (
                <Button
                  size="lg"
                  disabled={mo.blockers.length > 0 || choosing}
                  onClick={() => {
                    if (window.confirm(m.close_confirm())) close.mutate({ month: mo.month });
                  }}
                >
                  <LockIcon />
                  {m.close_month()}
                </Button>
              ) : (
                <>
                  {latest ? (
                    <a
                      href={`/api/reports/${latest.id}/pdf`}
                      download
                      className={buttonVariants({ size: "lg" })}
                    >
                      <DownloadIcon />
                      {m.download_report({ version: String(latest.version) })}
                    </a>
                  ) : null}
                  <PaidControl month={mo} onSuccess={onSuccess} />
                  {mo.status === "closed" ? <ReopenDialog month={mo.month} onSuccess={onSuccess} /> : null}
                </>
              )}
              {mo.reports.length > 1 ? (
                <Link to="/reports" className="text-sm text-primary">
                  {m.all_versions({ count: String(mo.reports.length) })}
                </Link>
              ) : null}
            </CardContent>
          </Card>
        </div>
      </div>
    </div>
  );
}

function PaidControl({ month: mo, onSuccess }: { month: Month; onSuccess: (m: Month) => void }) {
  const [date, setDate] = useState(todayISO());
  const paid = useMutation({ ...getSetMonthPaidMutationOptions(), onSuccess });
  if (mo.status === "paid") {
    return (
      <div className="flex items-center justify-between gap-2 text-sm">
        <span>{m.paid_on({ date: formatDate(mo.paidOn) })}</span>
        <Button
          variant="ghost"
          size="sm"
          onClick={() => paid.mutate({ month: mo.month, data: { paidOn: "" } })}
        >
          {m.undo()}
        </Button>
      </div>
    );
  }
  return (
    <form
      className="flex flex-wrap items-end gap-2"
      onSubmit={(e) => {
        e.preventDefault();
        paid.mutate({ month: mo.month, data: { paidOn: date } });
      }}
    >
      <FormField label={m.paid_on_label()} htmlFor="paid" className="min-w-36 flex-1">
        <Input id="paid" type="date" value={date} onChange={(e) => setDate(e.target.value)} required />
      </FormField>
      <Button type="submit" variant="outline" className="flex-1" disabled={paid.isPending}>
        {m.mark_paid()}
      </Button>
    </form>
  );
}

function ReopenDialog({ month, onSuccess }: { month: string; onSuccess: (m: Month) => void }) {
  const [open, setOpen] = useState(false);
  const [reason, setReason] = useState("");
  const reopen = useMutation({
    ...getReopenMonthMutationOptions(),
    onSuccess: (data) => {
      onSuccess(data);
      setOpen(false);
    },
  });
  return (
    <Dialog open={open} onOpenChange={setOpen}>
      <Button variant="outline" onClick={() => setOpen(true)}>
        <RotateCcwIcon />
        {m.reopen_month()}
      </Button>
      <DialogContent>
        <DialogHeader>
          <DialogTitle>{m.reopen_month()}</DialogTitle>
          <DialogDescription>{m.reopen_text()}</DialogDescription>
        </DialogHeader>
        <form
          className="grid gap-4"
          onSubmit={(e) => {
            e.preventDefault();
            reopen.mutate({ month, data: { reason } });
          }}
        >
          <FormField label={m.reason()} htmlFor="reason">
            <Input
              id="reason"
              value={reason}
              onChange={(e) => setReason(e.target.value)}
              required
              autoFocus
            />
          </FormField>
          <Button type="submit" disabled={!reason.trim() || reopen.isPending}>
            {m.reopen_month()}
          </Button>
        </form>
      </DialogContent>
    </Dialog>
  );
}
