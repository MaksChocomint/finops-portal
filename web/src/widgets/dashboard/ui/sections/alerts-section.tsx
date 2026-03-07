import { Bell } from "lucide-react";
import type { AlertItem } from "@/entities/finops/model/types";
import { cls } from "@/shared/lib/cls";
import { UiButton, UiPanel, UiSectionTitle } from "@/shared/ui";

type Props = {
  t: Record<string, string>;
  alerts: AlertItem[];
  onReadAlert: (id: string) => Promise<void> | void;
};

export function AlertsSection({ t, alerts, onReadAlert }: Props) {
  return (
    <UiPanel>
      <UiSectionTitle icon={<Bell size={18} />}>{t.alerts}</UiSectionTitle>
      <div className="list">
        {alerts.map((alert) => (
          <div key={alert.id} className={cls("alert-item", alert.isRead && "read")}>
            <div>
              <strong>{alert.severity}</strong>
              <p>{alert.message}</p>
            </div>
            {!alert.isRead ? (
              <UiButton size="sm" onClick={() => onReadAlert(alert.id)}>
                {t.markRead}
              </UiButton>
            ) : null}
          </div>
        ))}
      </div>
    </UiPanel>
  );
}
