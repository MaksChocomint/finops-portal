import type { FormEvent } from "react";
import type {
  AlertItem,
  CommentItem,
  ImportItem,
  Lang,
  MetricCatalogItem,
  MyDay,
  PlanFactItem,
  TaskItem,
  Theme,
  TicketItem,
} from "@/entities/finops/model/types";

export type DashboardShellProps = {
  i18n: {
    lang: Lang;
    theme: Theme;
    t: Record<string, string>;
    setLang: (lang: Lang) => void;
    setTheme: (theme: Theme) => void;
  };
  data: {
    myDay: MyDay | null;
    planFact: PlanFactItem[];
    catalog: MetricCatalogItem[];
    imports: ImportItem[];
    alerts: AlertItem[];
    tasks: TaskItem[];
    tickets: TicketItem[];
    openTickets: TicketItem[];
    progressTickets: TicketItem[];
    doneTickets: TicketItem[];
    comments: CommentItem[];
    error: string;
  };
  metricEditor: {
    selectedMetricCode: string;
    metricName: string;
    metricDesc: string;
    metricFormula: string;
    metricUnit: string;
    setSelectedMetricCode: (code: string) => void;
    setMetricName: (value: string) => void;
    setMetricDesc: (value: string) => void;
    setMetricFormula: (value: string) => void;
    setMetricUnit: (value: string) => void;
    saveMetric: () => Promise<void> | void;
  };
  importer: {
    importText: string;
    setImportText: (value: string) => void;
    runImport: () => Promise<void> | void;
  };
  tickets: {
    ticketTitle: string;
    setTicketTitle: (value: string) => void;
    ticketDescription: string;
    setTicketDescription: (value: string) => void;
    ticketPriority: "low" | "medium" | "high";
    setTicketPriority: (value: "low" | "medium" | "high") => void;
    selectedTicketId: string;
    setSelectedTicketId: (value: string) => void;
    newComment: string;
    setNewComment: (value: string) => void;
    createTicket: (event: FormEvent) => Promise<void> | void;
    updateTicketStatus: (ticketId: string, status: TicketItem["status"]) => Promise<void> | void;
    addComment: (event: FormEvent) => Promise<void> | void;
  };
  actions: {
    readAlert: (id: string) => Promise<void> | void;
    updateTaskStatus: (taskId: string, status: TaskItem["status"]) => Promise<void> | void;
    exportCsv: () => Promise<void> | void;
  };
  onLogout: () => void;
};
