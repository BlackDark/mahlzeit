import { createFileRoute, Link } from "@tanstack/react-router";
import { PageHeader } from "@/components/common";
import { ImportLogCard } from "@/components/import-log";
import { ReaderInfoCard } from "@/components/reader-info";
import { PasswordCard, ProfileCard } from "@/components/settings-account";
import { AgentAccessCard } from "@/components/settings-agents";
import { CompanyCard, RatesCard } from "@/components/settings-company";
import { FolderCard, MailCard } from "@/components/settings-integrations";
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs";
import { m } from "@/paraglide/messages";

const sections = ["company", "account", "integrations", "imports"] as const;
type Section = (typeof sections)[number];

export const Route = createFileRoute("/_app/settings")({
  validateSearch: (search: Record<string, unknown>): { section?: Section } => ({
    section: sections.includes(search.section as Section) ? (search.section as Section) : undefined,
  }),
  component: SettingsPage,
});

function SettingsPage() {
  const { section = "company" } = Route.useSearch();
  const labels = {
    company: m.settings_section_company(),
    account: m.settings_section_account(),
    integrations: m.settings_section_integrations(),
    imports: m.settings_section_imports(),
  };
  return (
    <>
      <PageHeader title={m.nav_settings()} />
      <Tabs value={section}>
        <TabsList
          aria-label={m.settings_navigation()}
          className="mb-2 flex-wrap group-data-horizontal/tabs:h-auto"
        >
          {sections.map((key) => (
            <TabsTrigger
              key={key}
              value={key}
              nativeButton={false}
              render={<Link to="/settings" search={{ section: key }} />}
              className="h-9 px-3"
            >
              {labels[key]}
            </TabsTrigger>
          ))}
        </TabsList>
        <TabsContent value="company" className="grid gap-4 lg:grid-cols-2">
          <CompanyCard />
          <RatesCard />
        </TabsContent>
        <TabsContent value="account" className="grid gap-4 lg:grid-cols-2">
          <ProfileCard />
          <PasswordCard />
        </TabsContent>
        <TabsContent value="integrations" className="grid gap-4 lg:grid-cols-2">
          <ReaderInfoCard />
          <MailCard />
          <FolderCard />
          <AgentAccessCard />
        </TabsContent>
        <TabsContent value="imports">
          <ImportLogCard />
        </TabsContent>
      </Tabs>
    </>
  );
}
