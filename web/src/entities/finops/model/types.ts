export type Lang = "ru" | "en" | "zh";
export type Theme = "light" | "dark";

export type LoginResponse = {
  accessToken: string;
  user: {
    id: string;
    email: string;
    fullName: string;
    role: string;
  };
};

export type TaskItem = {
  id: string;
  title: string;
  status: "todo" | "in_progress" | "done";
  ownerRole: string;
  dueAt: string;
};

export type TicketItem = {
  id: string;
  title: string;
  description: string;
  priority: "low" | "medium" | "high";
  status: "open" | "in_progress" | "done";
  createdAt: string;
  author: string;
};

export type CommentItem = {
  id: string;
  message: string;
  author: string;
  createdAt: string;
};

export type AlertItem = {
  id: string;
  type: string;
  severity: string;
  message: string;
  isRead: boolean;
  createdAt: string;
};

export type ImportItem = {
  id: string;
  source: string;
  status: "success" | "failed" | "running";
  rowsTotal: number;
  rowsLoaded: number;
  errorMessage: string;
  createdAt: string;
};

export type MetricCatalogItem = {
  code: string;
  name: string;
  description: string;
  formula: string;
  unit: string;
};

export type PlanFactItem = {
  productName: string;
  metricCode: string;
  metricName: string;
  plan: number;
  fact: number;
  date: string;
};

export type MyDay = {
  tasksToday: number;
  overdueTasks: number;
  openTickets: number;
  unreadAlerts: number;
};

export type DashboardData = {
  myDay: MyDay | null;
  planFact: PlanFactItem[];
  catalog: MetricCatalogItem[];
  imports: ImportItem[];
  alerts: AlertItem[];
  tasks: TaskItem[];
  tickets: TicketItem[];
};
