import { FormEvent, useEffect, useState } from "react";
import { useAuthStore } from "@/entities/session/model/auth-store";
import type { TaskItem, TicketItem } from "@/entities/finops/model/types";
import {
  exportMetricsCsv,
  getDashboardData,
  getTicketComments,
  login,
  markAlertRead,
  patchTaskStatus,
  patchTicketStatus,
  postTicket,
  postTicketComment,
  runMetricsImport,
  saveMetricCatalog,
} from "@/entities/finops/api/finops-api";
import { useDashboardDataState } from "@/pages/dashboard/model/hooks/use-dashboard-data-state";
import { useImporterState } from "@/pages/dashboard/model/hooks/use-importer-state";
import { useLoginFormState } from "@/pages/dashboard/model/hooks/use-login-form-state";
import { useMetricEditorState } from "@/pages/dashboard/model/hooks/use-metric-editor-state";
import { useTicketState } from "@/pages/dashboard/model/hooks/use-ticket-state";
import { useUiPreferences } from "@/pages/dashboard/model/hooks/use-ui-preferences";

export function useDashboardPageModel() {
  const { token, user, setAuth, logout } = useAuthStore();

  const i18n = useUiPreferences();
  const loginForm = useLoginFormState();
  const dataState = useDashboardDataState();
  const metricEditor = useMetricEditorState(dataState.catalog);
  const importer = useImporterState();
  const ticketsState = useTicketState();

  const [error, setError] = useState("");

  useEffect(() => {
    if (!token) return;
    void loadAll(token);
  }, [token]);

  useEffect(() => {
    if (!token || !ticketsState.selectedTicketId) return;
    void loadComments(token, ticketsState.selectedTicketId);
  }, [token, ticketsState.selectedTicketId]);

  function setHandledError(err: unknown) {
    setError((err as Error).message);
  }

  async function doLogin(event: FormEvent) {
    event.preventDefault();
    loginForm.setLoading(true);
    setError("");
    try {
      const data = await login(loginForm.email, loginForm.password);
      setAuth(data.accessToken, data.user);
    } catch (err) {
      setHandledError(err);
    } finally {
      loginForm.setLoading(false);
    }
  }

  async function loadAll(activeToken: string) {
    setError("");
    try {
      const data = await getDashboardData(activeToken);
      dataState.applyData(data);

      if (!metricEditor.selectedMetricCode && data.catalog.length > 0) {
        metricEditor.setSelectedMetricCode(data.catalog[0].code);
      }
      if (!ticketsState.selectedTicketId && data.tickets.length > 0) {
        ticketsState.setSelectedTicketId(data.tickets[0].id);
      }
    } catch (err) {
      setHandledError(err);
    }
  }

  async function loadComments(activeToken: string, ticketId: string) {
    try {
      dataState.setComments(await getTicketComments(activeToken, ticketId));
    } catch (err) {
      setHandledError(err);
    }
  }

  async function runImport() {
    if (!token) return;
    try {
      await runMetricsImport(token, importer.importText);
      await loadAll(token);
    } catch (err) {
      setHandledError(err);
    }
  }

  async function saveMetric() {
    if (!token || !metricEditor.selectedMetricCode) return;
    try {
      await saveMetricCatalog(token, metricEditor.selectedMetricCode, {
        name: metricEditor.metricName,
        description: metricEditor.metricDesc,
        formula: metricEditor.metricFormula,
        unit: metricEditor.metricUnit,
      });
      await loadAll(token);
    } catch (err) {
      setHandledError(err);
    }
  }

  async function readAlert(alertId: string) {
    if (!token) return;
    try {
      await markAlertRead(token, alertId);
      await loadAll(token);
    } catch (err) {
      setHandledError(err);
    }
  }

  async function updateTaskStatus(taskId: string, status: TaskItem["status"]) {
    if (!token) return;
    try {
      await patchTaskStatus(token, taskId, status);
      await loadAll(token);
    } catch (err) {
      setHandledError(err);
    }
  }

  async function createTicket(event: FormEvent) {
    event.preventDefault();
    if (!token) return;
    try {
      await postTicket(token, {
        title: ticketsState.ticketTitle,
        description: ticketsState.ticketDescription,
        priority: ticketsState.ticketPriority,
      });
      ticketsState.setTicketTitle("");
      ticketsState.setTicketDescription("");
      await loadAll(token);
    } catch (err) {
      setHandledError(err);
    }
  }

  async function updateTicketStatus(ticketId: string, status: TicketItem["status"]) {
    if (!token) return;
    try {
      await patchTicketStatus(token, ticketId, status);
      await loadAll(token);
    } catch (err) {
      setHandledError(err);
    }
  }

  async function addComment(event: FormEvent) {
    event.preventDefault();
    if (!token || !ticketsState.selectedTicketId || !ticketsState.newComment.trim()) return;
    try {
      await postTicketComment(token, ticketsState.selectedTicketId, ticketsState.newComment.trim());
      ticketsState.setNewComment("");
      await loadComments(token, ticketsState.selectedTicketId);
    } catch (err) {
      setHandledError(err);
    }
  }

  async function exportCsv() {
    if (!token) return;
    try {
      await exportMetricsCsv(token);
    } catch (err) {
      setHandledError(err);
    }
  }

  return {
    auth: { token, user, logout, setAuth },
    i18n,
    login: {
      loading: loginForm.loading,
      email: loginForm.email,
      password: loginForm.password,
      setEmail: loginForm.setEmail,
      setPassword: loginForm.setPassword,
      doLogin,
    },
    data: {
      myDay: dataState.myDay,
      planFact: dataState.planFact,
      catalog: dataState.catalog,
      imports: dataState.imports,
      alerts: dataState.alerts,
      tasks: dataState.tasks,
      tickets: dataState.tickets,
      openTickets: dataState.openTickets,
      progressTickets: dataState.progressTickets,
      doneTickets: dataState.doneTickets,
      comments: dataState.comments,
      error,
    },
    metricEditor: {
      selectedMetricCode: metricEditor.selectedMetricCode,
      setSelectedMetricCode: metricEditor.setSelectedMetricCode,
      metricName: metricEditor.metricName,
      setMetricName: metricEditor.setMetricName,
      metricDesc: metricEditor.metricDesc,
      setMetricDesc: metricEditor.setMetricDesc,
      metricFormula: metricEditor.metricFormula,
      setMetricFormula: metricEditor.setMetricFormula,
      metricUnit: metricEditor.metricUnit,
      setMetricUnit: metricEditor.setMetricUnit,
      saveMetric,
    },
    importer: {
      importText: importer.importText,
      setImportText: importer.setImportText,
      runImport,
    },
    tickets: {
      ticketTitle: ticketsState.ticketTitle,
      setTicketTitle: ticketsState.setTicketTitle,
      ticketDescription: ticketsState.ticketDescription,
      setTicketDescription: ticketsState.setTicketDescription,
      ticketPriority: ticketsState.ticketPriority,
      setTicketPriority: ticketsState.setTicketPriority,
      selectedTicketId: ticketsState.selectedTicketId,
      setSelectedTicketId: ticketsState.setSelectedTicketId,
      newComment: ticketsState.newComment,
      setNewComment: ticketsState.setNewComment,
      createTicket,
      updateTicketStatus,
      addComment,
    },
    actions: { readAlert, updateTaskStatus, exportCsv },
  };
}
