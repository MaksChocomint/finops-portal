import { useMemo, useState } from "react";
import type {
  AlertItem,
  CommentItem,
  ImportItem,
  MetricCatalogItem,
  MyDay,
  PlanFactItem,
  TaskItem,
  TicketItem,
} from "@/entities/finops/model/types";
import type { DashboardPayload } from "@/entities/finops/api/finops-api";

export function useDashboardDataState() {
  const [myDay, setMyDay] = useState<MyDay | null>(null);
  const [planFact, setPlanFact] = useState<PlanFactItem[]>([]);
  const [catalog, setCatalog] = useState<MetricCatalogItem[]>([]);
  const [imports, setImports] = useState<ImportItem[]>([]);
  const [alerts, setAlerts] = useState<AlertItem[]>([]);
  const [tasks, setTasks] = useState<TaskItem[]>([]);
  const [tickets, setTickets] = useState<TicketItem[]>([]);
  const [comments, setComments] = useState<CommentItem[]>([]);

  const openTickets = useMemo(
    () => tickets.filter((ticket) => ticket.status === "open"),
    [tickets],
  );
  const progressTickets = useMemo(
    () => tickets.filter((ticket) => ticket.status === "in_progress"),
    [tickets],
  );
  const doneTickets = useMemo(
    () => tickets.filter((ticket) => ticket.status === "done"),
    [tickets],
  );

  function applyData(payload: DashboardPayload) {
    setMyDay(payload.myDay);
    setPlanFact(payload.planFact);
    setCatalog(payload.catalog);
    setImports(payload.imports);
    setAlerts(payload.alerts);
    setTasks(payload.tasks);
    setTickets(payload.tickets);
  }

  return {
    myDay,
    planFact,
    catalog,
    imports,
    alerts,
    tasks,
    tickets,
    comments,
    setComments,
    openTickets,
    progressTickets,
    doneTickets,
    applyData,
  };
}
