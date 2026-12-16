import { useMutation, useQueryClient } from "@tanstack/react-query";
import { Link, Outlet, useNavigate } from "@tanstack/react-router";
import {
  ArrowUpRightIcon,
  CalendarDaysIcon,
  FileTextIcon,
  HomeIcon,
  LogOutIcon,
  ReceiptIcon,
  SettingsIcon,
  UserIcon,
  UtensilsIcon,
} from "lucide-react";
import type * as React from "react";
import { logoutMutation } from "@/api/gen/@tanstack/react-query.gen";
import { ReceiptCapture } from "@/components/receipt-capture";
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu";
import {
  Sidebar,
  SidebarContent,
  SidebarFooter,
  SidebarHeader,
  SidebarMenu,
  SidebarMenuButton,
  SidebarMenuItem,
  SidebarProvider,
} from "@/components/ui/sidebar";
import { sessionQuery, useSession, useUser } from "@/lib/session";
import { cn } from "@/lib/utils";
import { versionLinkInfo } from "@/lib/version";
import { m } from "@/paraglide/messages";

type NavItem = {
  to: "/" | "/receipts" | "/month" | "/reports" | "/settings";
  label: () => string;
  icon: React.ComponentType<{ className?: string }>;
  exact?: boolean;
};

const nav: NavItem[] = [
  { to: "/", label: m.nav_home, icon: HomeIcon, exact: true },
  { to: "/receipts", label: m.nav_receipts, icon: ReceiptIcon },
  { to: "/month", label: m.nav_month, icon: CalendarDaysIcon },
  { to: "/reports", label: m.nav_reports, icon: FileTextIcon },
];

export function AppShell() {
  const user = useUser();
  const { data: session } = useSession();
  const qc = useQueryClient();
  const navigate = useNavigate();
  const logout = useMutation({
    ...logoutMutation(),
    onSuccess: (data) => {
      qc.clear();
      qc.setQueryData(sessionQuery.queryKey, data);
      navigate({ to: "/login" });
    },
  });

  return (
    <SidebarProvider style={{ "--sidebar-width": "15rem" } as React.CSSProperties}>
      <a
        href="#main"
        className="sr-only focus:not-sr-only focus:absolute focus:z-50 focus:m-2 focus:rounded focus:bg-card focus:p-2"
      >
        {m.skip_to_content()}
      </a>
      {/* Desktop sidebar */}
      <Sidebar collapsible="none" className="sticky top-0 hidden h-dvh border-r md:flex">
        <SidebarHeader className="flex-row items-center px-5 py-5">
          <Logo />
          <span className="text-lg font-semibold tracking-tight">{m.app_name()}</span>
        </SidebarHeader>
        <SidebarContent>
          <nav className="px-3" aria-label={m.nav_main()}>
            <SidebarMenu className="gap-0.5">
              {nav.map((item) => (
                <SidebarNavItem key={item.to} item={item} />
              ))}
            </SidebarMenu>
          </nav>
          <div className="px-3 pt-4">
            <ReceiptCapture variant="outline" className="w-full justify-start" />
          </div>
        </SidebarContent>
        <SidebarFooter className="border-t p-3">
          <SidebarMenu className="gap-0.5">
            <SidebarNavItem item={{ to: "/settings", label: m.nav_settings, icon: SettingsIcon }} />
            <SidebarMenuItem>
              <SidebarMenuButton className={sidebarItem} onClick={() => logout.mutate({})}>
                <LogOutIcon />
                {m.logout()}
              </SidebarMenuButton>
            </SidebarMenuItem>
          </SidebarMenu>
          <div className="flex items-center justify-between gap-2 px-3 text-xs text-muted-foreground">
            <span className="truncate">{user.name}</span>
            <VersionLink version={session?.version} />
          </div>
        </SidebarFooter>
      </Sidebar>

      <div className="min-w-0 flex-1">
        {/* Mobile top bar */}
        <header className="sticky top-0 z-30 flex h-14 items-center justify-between border-b bg-card/95 px-4 pt-[env(safe-area-inset-top)] backdrop-blur md:hidden">
          <div className="flex items-center gap-2">
            <Logo />
            <span className="font-semibold">{m.app_name()}</span>
          </div>
          <DropdownMenu>
            <DropdownMenuTrigger className="rounded-full p-2 hover:bg-accent" aria-label={m.account_menu()}>
              <UserIcon className="size-5" />
            </DropdownMenuTrigger>
            <DropdownMenuContent align="end" className="w-auto min-w-44">
              <div className="flex items-center justify-between gap-3 px-2.5 py-1.5 text-xs text-muted-foreground">
                <span className="truncate">{user.name}</span>
                <VersionLink version={session?.version} />
              </div>
              <DropdownMenuItem className="px-2.5 py-2" onClick={() => navigate({ to: "/settings" })}>
                <SettingsIcon />
                {m.nav_settings()}
              </DropdownMenuItem>
              <DropdownMenuItem className="px-2.5 py-2" onClick={() => logout.mutate({})}>
                <LogOutIcon />
                {m.logout()}
              </DropdownMenuItem>
            </DropdownMenuContent>
          </DropdownMenu>
        </header>

        <main id="main" className="min-w-0 pb-24 md:pb-10">
          <div className="mx-auto w-full max-w-5xl px-4 py-5 sm:px-6 md:py-8">
            <Outlet />
          </div>
        </main>
      </div>

      {/* shadcn has no bottom navigation: its Sidebar hides the links behind a sheet on phones. */}
      <nav
        aria-label={m.nav_main()}
        className="fixed inset-x-0 bottom-0 z-30 grid grid-cols-5 border-t bg-card/95 pb-[env(safe-area-inset-bottom)] backdrop-blur md:hidden"
      >
        {nav.slice(0, 2).map((item) => (
          <MobileNavLink key={item.to} item={item} />
        ))}
        <div className="flex items-center justify-center">
          <ReceiptCapture iconOnly />
        </div>
        {nav.slice(2).map((item) => (
          <MobileNavLink key={item.to} item={item} />
        ))}
      </nav>
    </SidebarProvider>
  );
}

const sidebarItem = "h-9 gap-3 px-3 text-muted-foreground";

function SidebarNavItem({ item }: { item: NavItem }) {
  return (
    <SidebarMenuItem>
      <SidebarMenuButton
        render={<Link to={item.to} activeOptions={{ exact: item.exact }} />}
        className={cn(
          sidebarItem,
          "font-medium data-[status=active]:bg-sidebar-accent data-[status=active]:text-sidebar-accent-foreground",
        )}
      >
        <item.icon />
        {item.label()}
      </SidebarMenuButton>
    </SidebarMenuItem>
  );
}

function MobileNavLink({ item }: { item: NavItem }) {
  return (
    <Link
      to={item.to}
      activeOptions={{ exact: item.exact }}
      className="flex flex-col items-center gap-0.5 py-2 text-[11px] font-medium text-muted-foreground data-[status=active]:text-primary"
    >
      <item.icon className="size-5" />
      {item.label()}
    </Link>
  );
}

function VersionLink({ version }: { version: string | undefined }) {
  const info = versionLinkInfo(version);
  if (!info) return null;
  return (
    <a
      href={info.href}
      target="_blank"
      rel="noopener noreferrer"
      title={m.app_version_title({ version: info.label })}
      className="group inline-flex shrink-0 items-center gap-0.5 font-mono text-[11px] tabular text-muted-foreground/75 transition-colors hover:text-foreground hover:underline underline-offset-4"
    >
      <span>{info.label}</span>
      <ArrowUpRightIcon
        className="size-3 opacity-60 transition-opacity group-hover:opacity-100"
        aria-hidden="true"
      />
    </a>
  );
}

export function Logo() {
  return (
    <span className="grid size-8 place-items-center rounded-lg bg-primary text-primary-foreground">
      <UtensilsIcon className="size-4.5" />
    </span>
  );
}
