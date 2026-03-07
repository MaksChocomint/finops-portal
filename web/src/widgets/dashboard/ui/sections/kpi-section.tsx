import { AlertTriangle, Bell, ListChecks, Ticket } from "lucide-react";
import type { MyDay } from "@/entities/finops/model/types";
import { UiPanel } from "@/shared/ui";

type Props = {
  t: Record<string, string>;
  myDay: MyDay | null;
};

export function KpiSection({ t, myDay }: Props) {
  return (
    <section className="kpi-grid">
      <UiPanel className="kpi-card">
        <span className="kpi-icon">
          <ListChecks size={16} />
        </span>
        <h3>{t.tasks}</h3>
        <strong>{myDay?.tasksToday ?? 0}</strong>
      </UiPanel>
      <UiPanel className="kpi-card">
        <span className="kpi-icon">
          <AlertTriangle size={16} />
        </span>
        <h3>{t.overdue}</h3>
        <strong>{myDay?.overdueTasks ?? 0}</strong>
      </UiPanel>
      <UiPanel className="kpi-card">
        <span className="kpi-icon">
          <Ticket size={16} />
        </span>
        <h3>{t.openTickets}</h3>
        <strong>{myDay?.openTickets ?? 0}</strong>
      </UiPanel>
      <UiPanel className="kpi-card">
        <span className="kpi-icon">
          <Bell size={16} />
        </span>
        <h3>{t.unreadAlerts}</h3>
        <strong>{myDay?.unreadAlerts ?? 0}</strong>
      </UiPanel>
    </section>
  );
}
