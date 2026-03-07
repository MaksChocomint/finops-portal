import type { DashboardShellProps } from "@/widgets/dashboard/ui/dashboard-shell.props";
import { DashboardTopbar } from "@/widgets/dashboard/ui/components/dashboard-topbar";
import { ErrorBanner } from "@/widgets/dashboard/ui/components/error-banner";
import { AlertsSection } from "@/widgets/dashboard/ui/sections/alerts-section";
import { CommentsSection } from "@/widgets/dashboard/ui/sections/comments-section";
import { ImportCenterSection } from "@/widgets/dashboard/ui/sections/import-center-section";
import { KpiSection } from "@/widgets/dashboard/ui/sections/kpi-section";
import { MetricCatalogSection } from "@/widgets/dashboard/ui/sections/metric-catalog-section";
import { PlanFactSection } from "@/widgets/dashboard/ui/sections/plan-fact-section";
import { ProcessTasksSection } from "@/widgets/dashboard/ui/sections/process-tasks-section";
import { TicketsSection } from "@/widgets/dashboard/ui/sections/tickets-section";

export function DashboardShell(props: DashboardShellProps) {
  const { i18n, data, metricEditor, importer, tickets, actions, onLogout } = props;

  return (
    <div className="app">
      <DashboardTopbar
        lang={i18n.lang}
        theme={i18n.theme}
        t={i18n.t}
        onLangChange={i18n.setLang}
        onThemeChange={i18n.setTheme}
        onExportCsv={actions.exportCsv}
        onLogout={onLogout}
      />

      <ErrorBanner error={data.error} />
      <KpiSection t={i18n.t} myDay={data.myDay} />

      <section className="grid two">
        <PlanFactSection t={i18n.t} planFact={data.planFact} />
        <AlertsSection t={i18n.t} alerts={data.alerts} onReadAlert={actions.readAlert} />
      </section>

      <section className="grid two">
        <MetricCatalogSection
          t={i18n.t}
          catalog={data.catalog}
          selectedMetricCode={metricEditor.selectedMetricCode}
          metricName={metricEditor.metricName}
          metricDesc={metricEditor.metricDesc}
          metricFormula={metricEditor.metricFormula}
          metricUnit={metricEditor.metricUnit}
          onMetricCodeChange={metricEditor.setSelectedMetricCode}
          onMetricNameChange={metricEditor.setMetricName}
          onMetricDescChange={metricEditor.setMetricDesc}
          onMetricFormulaChange={metricEditor.setMetricFormula}
          onMetricUnitChange={metricEditor.setMetricUnit}
          onSaveMetric={metricEditor.saveMetric}
        />
        <ImportCenterSection
          t={i18n.t}
          imports={data.imports}
          importText={importer.importText}
          onImportTextChange={importer.setImportText}
          onRunImport={importer.runImport}
        />
      </section>

      <section className="grid two">
        <ProcessTasksSection t={i18n.t} tasks={data.tasks} onTaskStatusChange={actions.updateTaskStatus} />
        <TicketsSection
          t={i18n.t}
          ticketTitle={tickets.ticketTitle}
          ticketDescription={tickets.ticketDescription}
          ticketPriority={tickets.ticketPriority}
          selectedTicketId={tickets.selectedTicketId}
          openTickets={data.openTickets}
          progressTickets={data.progressTickets}
          doneTickets={data.doneTickets}
          onTicketTitleChange={tickets.setTicketTitle}
          onTicketDescriptionChange={tickets.setTicketDescription}
          onTicketPriorityChange={tickets.setTicketPriority}
          onSelectedTicketChange={tickets.setSelectedTicketId}
          onCreateTicket={tickets.createTicket}
          onTicketStatusChange={tickets.updateTicketStatus}
        />
      </section>

      <CommentsSection
        t={i18n.t}
        tickets={data.tickets}
        comments={data.comments}
        selectedTicketId={tickets.selectedTicketId}
        newComment={tickets.newComment}
        onSelectedTicketChange={tickets.setSelectedTicketId}
        onNewCommentChange={tickets.setNewComment}
        onAddComment={tickets.addComment}
      />
    </div>
  );
}
