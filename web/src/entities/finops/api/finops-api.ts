import { api, API_BASE } from "@/shared/api/client";
import type {
  AlertItem,
  CommentItem,
  ImportItem,
  LoginResponse,
  MetricCatalogItem,
  MyDay,
  PlanFactItem,
  TaskItem,
  TicketItem,
} from "@/entities/finops/model/types";

export type DashboardPayload = {
  myDay: MyDay;
  planFact: PlanFactItem[];
  catalog: MetricCatalogItem[];
  imports: ImportItem[];
  alerts: AlertItem[];
  tasks: TaskItem[];
  tickets: TicketItem[];
};

export async function login(email: string, password: string) {
  return api<LoginResponse>("/auth/login", {
    method: "POST",
    body: JSON.stringify({ email, password }),
  });
}

export async function getDashboardData(token: string) {
  const [myDay, planFact, catalog, imports, alerts, tasks, tickets] = await Promise.all([
    api<MyDay>("/dashboard/my-day", { token }),
    api<{ items: PlanFactItem[] }>("/metrics/plan-fact", { token }),
    api<{ items: MetricCatalogItem[] }>("/metrics/catalog", { token }),
    api<{ items: ImportItem[] }>("/imports", { token }),
    api<{ items: AlertItem[] }>("/alerts", { token }),
    api<{ items: TaskItem[] }>("/process-tasks", { token }),
    api<{ items: TicketItem[] }>("/tickets", { token }),
  ]);

  const payload: DashboardPayload = {
    myDay,
    planFact: planFact.items,
    catalog: catalog.items,
    imports: imports.items,
    alerts: alerts.items,
    tasks: tasks.items,
    tickets: tickets.items,
  };
  return payload;
}

export async function getTicketComments(token: string, ticketId: string) {
  const data = await api<{ items: CommentItem[] }>(`/tickets/${ticketId}/comments`, { token });
  return data.items;
}

export async function runMetricsImport(token: string, payload: string) {
  const parsed = JSON.parse(payload);
  return api("/metrics/import", { method: "POST", token, body: JSON.stringify(parsed) });
}

export async function saveMetricCatalog(
  token: string,
  code: string,
  payload: { name: string; description: string; formula: string; unit: string },
) {
  return api(`/metrics/${code}/catalog`, {
    method: "PATCH",
    token,
    body: JSON.stringify(payload),
  });
}

export async function markAlertRead(token: string, alertId: string) {
  return api(`/alerts/${alertId}/read`, { method: "PATCH", token, body: JSON.stringify({}) });
}

export async function patchTaskStatus(token: string, taskId: string, status: TaskItem["status"]) {
  return api(`/process-tasks/${taskId}/status`, {
    method: "PATCH",
    token,
    body: JSON.stringify({ status }),
  });
}

export async function postTicket(
  token: string,
  payload: { title: string; description: string; priority: "low" | "medium" | "high" },
) {
  return api("/tickets", { method: "POST", token, body: JSON.stringify(payload) });
}

export async function patchTicketStatus(token: string, ticketId: string, status: TicketItem["status"]) {
  return api(`/tickets/${ticketId}/status`, {
    method: "PATCH",
    token,
    body: JSON.stringify({ status }),
  });
}

export async function postTicketComment(token: string, ticketId: string, message: string) {
  return api(`/tickets/${ticketId}/comments`, {
    method: "POST",
    token,
    body: JSON.stringify({ message }),
  });
}

export async function exportMetricsCsv(token: string) {
  const res = await fetch(`${API_BASE}/reports/metrics.csv`, {
    headers: { Authorization: `Bearer ${token}` },
  });
  if (!res.ok) throw new Error(`Export failed ${res.status}`);
  const blob = await res.blob();
  const url = URL.createObjectURL(blob);
  const link = document.createElement("a");
  link.href = url;
  link.download = "metrics_report.csv";
  link.click();
  URL.revokeObjectURL(url);
}
