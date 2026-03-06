import { FormEvent, useEffect, useMemo, useState } from "react";
import {
  AlertTriangle,
  BarChart3,
  Bell,
  ClipboardList,
  Database,
  Download,
  Globe,
  History,
  Kanban,
  ListChecks,
  LogOut,
  MessageSquare,
  Moon,
  Sun,
  Ticket,
  Upload,
} from "lucide-react";
import { api, API_BASE } from "../../../shared/api/client";
import { useAuthStore } from "../../../entities/session/model/auth-store";

type Lang = "ru" | "en" | "zh";
type Theme = "light" | "dark";

type LoginResponse = {
  accessToken: string;
  user: { id: string; email: string; fullName: string; role: string };
};

type TaskItem = { id: string; title: string; status: "todo" | "in_progress" | "done"; ownerRole: string; dueAt: string };
type TicketItem = {
  id: string;
  title: string;
  description: string;
  priority: "low" | "medium" | "high";
  status: "open" | "in_progress" | "done";
  createdAt: string;
  author: string;
};
type CommentItem = { id: string; message: string; author: string; createdAt: string };
type AlertItem = { id: string; type: string; severity: string; message: string; isRead: boolean; createdAt: string };
type ImportItem = {
  id: string;
  source: string;
  status: "success" | "failed" | "running";
  rowsTotal: number;
  rowsLoaded: number;
  errorMessage: string;
  createdAt: string;
};
type MetricCatalogItem = { code: string; name: string; description: string; formula: string; unit: string };
type PlanFactItem = { productName: string; metricCode: string; metricName: string; plan: number; fact: number; date: string };

type MyDay = { tasksToday: number; overdueTasks: number; openTickets: number; unreadAlerts: number };

const appName = "Aurora Pulse";

const tx: Record<Lang, Record<string, string>> = {
  en: {
    subtitle: "Operations & Finance Workspace",
    login: "Sign In",
    loggingIn: "Signing in...",
    email: "Email",
    password: "Password",
    logout: "Log Out",
    lang: "Language",
    theme: "Theme",
    dark: "Dark",
    light: "Light",
    tasks: "Tasks",
    overdue: "Overdue",
    openTickets: "Open Tickets",
    unreadAlerts: "Unread Alerts",
    planFact: "Plan vs Fact",
    metricCatalog: "Metric Catalog",
    importCenter: "Import Center",
    importRows: "Import Rows (JSON)",
    runImport: "Run Import",
    importHistory: "Import History",
    alerts: "Alerts",
    markRead: "Mark Read",
    processes: "Process Tasks",
    tickets: "Tickets Board",
    comments: "Comments",
    addComment: "Add Comment",
    exportCsv: "Export CSV",
    saveMetric: "Save Metric",
    title: "Title",
    description: "Description",
    createTicket: "Create Ticket",
    status: "Status",
    due: "Due",
    owner: "Owner",
    task: "Task",
    product: "Product",
    metric: "Metric",
    plan: "Plan",
    fact: "Fact",
    delta: "Delta",
    source: "Source",
    rows: "Rows",
    errorLabel: "Error",
    open: "Open",
    inProgress: "In Progress",
    done: "Done",
    demo: "Demo: analyst@finops.local / analyst123",
  },
  ru: {
    subtitle: "Рабочее пространство финансов и операций",
    login: "Войти",
    loggingIn: "Вход...",
    email: "Email",
    password: "Пароль",
    logout: "Выйти",
    lang: "Язык",
    theme: "Тема",
    dark: "Темная",
    light: "Светлая",
    tasks: "Задачи",
    overdue: "Просрочено",
    openTickets: "Открытые тикеты",
    unreadAlerts: "Непрочитанные алерты",
    planFact: "План и факт",
    metricCatalog: "Каталог метрик",
    importCenter: "Центр импорта",
    importRows: "Строки импорта (JSON)",
    runImport: "Запустить импорт",
    importHistory: "История импортов",
    alerts: "Алерты",
    markRead: "Прочитано",
    processes: "Регламентные задачи",
    tickets: "Доска тикетов",
    comments: "Комментарии",
    addComment: "Добавить комментарий",
    exportCsv: "Экспорт CSV",
    saveMetric: "Сохранить метрику",
    title: "Заголовок",
    description: "Описание",
    createTicket: "Создать тикет",
    status: "Статус",
    due: "Срок",
    owner: "Ответственный",
    task: "Задача",
    product: "Продукт",
    metric: "Метрика",
    plan: "План",
    fact: "Факт",
    delta: "Отклонение",
    source: "Источник",
    rows: "Строки",
    errorLabel: "Ошибка",
    open: "Новые",
    inProgress: "В работе",
    done: "Готово",
    demo: "Демо: analyst@finops.local / analyst123",
  },
  zh: {
    subtitle: "\u8d22\u52a1\u4e0e\u8fd0\u8425\u5de5\u4f5c\u53f0",
    login: "\u767b\u5f55",
    loggingIn: "\u767b\u5f55\u4e2d...",
    email: "\u90ae\u7bb1",
    password: "\u5bc6\u7801",
    logout: "\u9000\u51fa",
    lang: "\u8bed\u8a00",
    theme: "\u4e3b\u9898",
    dark: "\u6df1\u8272",
    light: "\u6d45\u8272",
    tasks: "\u4efb\u52a1",
    overdue: "\u903e\u671f",
    openTickets: "\u672a\u5b8c\u6210\u5de5\u5355",
    unreadAlerts: "\u672a\u8bfb\u544a\u8b66",
    planFact: "\u8ba1\u5212\u4e0e\u5b9e\u9645",
    metricCatalog: "\u6307\u6807\u76ee\u5f55",
    importCenter: "\u5bfc\u5165\u4e2d\u5fc3",
    importRows: "\u5bfc\u5165\u6570\u636e (JSON)",
    runImport: "\u6267\u884c\u5bfc\u5165",
    importHistory: "\u5bfc\u5165\u5386\u53f2",
    alerts: "\u544a\u8b66",
    markRead: "\u6807\u4e3a\u5df2\u8bfb",
    processes: "\u6d41\u7a0b\u4efb\u52a1",
    tickets: "\u5de5\u5355\u770b\u677f",
    comments: "\u8bc4\u8bba",
    addComment: "\u6dfb\u52a0\u8bc4\u8bba",
    exportCsv: "\u5bfc\u51fa CSV",
    saveMetric: "\u4fdd\u5b58\u6307\u6807",
    title: "\u6807\u9898",
    description: "\u63cf\u8ff0",
    createTicket: "\u521b\u5efa\u5de5\u5355",
    status: "\u72b6\u6001",
    due: "\u622a\u6b62",
    owner: "\u8d1f\u8d23\u4eba",
    task: "\u4efb\u52a1",
    product: "\u4ea7\u54c1",
    metric: "\u6307\u6807",
    plan: "\u8ba1\u5212",
    fact: "\u5b9e\u9645",
    delta: "\u5dee\u503c",
    source: "\u6765\u6e90",
    rows: "\u884c\u6570",
    errorLabel: "\u9519\u8bef",
    open: "\u5f85\u5904\u7406",
    inProgress: "\u8fdb\u884c\u4e2d",
    done: "\u5df2\u5b8c\u6210",
    demo: "\u6f14\u793a: analyst@finops.local / analyst123",
  },
};

function cls(...items: Array<string | false | null | undefined>) {
  return items.filter(Boolean).join(" ");
}

function langLabel(lang: Lang) {
  if (lang === "ru") return "RU";
  if (lang === "en") return "EN";
  return "\u4E2D\u6587";
}

export function DashboardPage() {
  const { token, user, setAuth, logout } = useAuthStore();
  const [lang, setLang] = useState<Lang>(() => (localStorage.getItem("lang") as Lang) || "ru");
  const [theme, setTheme] = useState<Theme>(() => (localStorage.getItem("theme") as Theme) || "light");
  const t = tx[lang];

  const [loading, setLoading] = useState(false);
  const [error, setError] = useState("");
  const [email, setEmail] = useState("analyst@finops.local");
  const [password, setPassword] = useState("analyst123");

  const [myDay, setMyDay] = useState<MyDay | null>(null);
  const [planFact, setPlanFact] = useState<PlanFactItem[]>([]);
  const [catalog, setCatalog] = useState<MetricCatalogItem[]>([]);
  const [imports, setImports] = useState<ImportItem[]>([]);
  const [alerts, setAlerts] = useState<AlertItem[]>([]);
  const [tasks, setTasks] = useState<TaskItem[]>([]);
  const [tickets, setTickets] = useState<TicketItem[]>([]);

  const [importText, setImportText] = useState(
    JSON.stringify(
      {
        rows: [
          { productCode: "Nova Pay", metricCode: "revenue", value: 21000000, date: new Date().toISOString().slice(0, 10) },
          { productCode: "Aurora Suite", metricCode: "churn", value: 2.9, date: new Date().toISOString().slice(0, 10) },
        ],
      },
      null,
      2,
    ),
  );

  const [ticketTitle, setTicketTitle] = useState("");
  const [ticketDescription, setTicketDescription] = useState("");
  const [ticketPriority, setTicketPriority] = useState<"low" | "medium" | "high">("medium");
  const [selectedTicketId, setSelectedTicketId] = useState("");
  const [comments, setComments] = useState<CommentItem[]>([]);
  const [newComment, setNewComment] = useState("");

  const [selectedMetricCode, setSelectedMetricCode] = useState("");
  const selectedMetric = useMemo(
    () => catalog.find((metric) => metric.code === selectedMetricCode) ?? null,
    [catalog, selectedMetricCode],
  );
  const [metricName, setMetricName] = useState("");
  const [metricDesc, setMetricDesc] = useState("");
  const [metricFormula, setMetricFormula] = useState("");
  const [metricUnit, setMetricUnit] = useState("");

  useEffect(() => {
    localStorage.setItem("lang", lang);
  }, [lang]);

  useEffect(() => {
    localStorage.setItem("theme", theme);
    document.documentElement.setAttribute("data-theme", theme);
  }, [theme]);

  useEffect(() => {
    if (selectedMetric) {
      setMetricName(selectedMetric.name);
      setMetricDesc(selectedMetric.description);
      setMetricFormula(selectedMetric.formula);
      setMetricUnit(selectedMetric.unit);
    }
  }, [selectedMetric]);

  useEffect(() => {
    if (!token) return;
    void loadAll(token);
  }, [token]);

  useEffect(() => {
    if (!token || !selectedTicketId) return;
    void loadComments(token, selectedTicketId);
  }, [token, selectedTicketId]);

  async function doLogin(e: FormEvent) {
    e.preventDefault();
    setError("");
    setLoading(true);
    try {
      const data = await api<LoginResponse>("/auth/login", {
        method: "POST",
        body: JSON.stringify({ email, password }),
      });
      setAuth(data.accessToken, data.user);
    } catch (err) {
      setError((err as Error).message);
    } finally {
      setLoading(false);
    }
  }

  async function loadAll(activeToken: string) {
    setError("");
    try {
      const [myDayRes, planFactRes, catalogRes, importsRes, alertsRes, tasksRes, ticketsRes] = await Promise.all([
        api<MyDay>("/dashboard/my-day", { token: activeToken }),
        api<{ items: PlanFactItem[] }>("/metrics/plan-fact", { token: activeToken }),
        api<{ items: MetricCatalogItem[] }>("/metrics/catalog", { token: activeToken }),
        api<{ items: ImportItem[] }>("/imports", { token: activeToken }),
        api<{ items: AlertItem[] }>("/alerts", { token: activeToken }),
        api<{ items: TaskItem[] }>("/process-tasks", { token: activeToken }),
        api<{ items: TicketItem[] }>("/tickets", { token: activeToken }),
      ]);

      setMyDay(myDayRes);
      setPlanFact(planFactRes.items);
      setCatalog(catalogRes.items);
      setImports(importsRes.items);
      setAlerts(alertsRes.items);
      setTasks(tasksRes.items);
      setTickets(ticketsRes.items);

      if (!selectedMetricCode && catalogRes.items.length > 0) {
        setSelectedMetricCode(catalogRes.items[0].code);
      }
      if (!selectedTicketId && ticketsRes.items.length > 0) {
        setSelectedTicketId(ticketsRes.items[0].id);
      }
    } catch (err) {
      setError((err as Error).message);
    }
  }

  async function loadComments(activeToken: string, ticketId: string) {
    try {
      const data = await api<{ items: CommentItem[] }>(`/tickets/${ticketId}/comments`, { token: activeToken });
      setComments(data.items);
    } catch (err) {
      setError((err as Error).message);
    }
  }

  async function runImport() {
    if (!token) return;
    try {
      const parsed = JSON.parse(importText);
      await api("/metrics/import", { method: "POST", token, body: JSON.stringify(parsed) });
      await loadAll(token);
    } catch (err) {
      setError((err as Error).message);
    }
  }

  async function saveMetric() {
    if (!token || !selectedMetricCode) return;
    try {
      await api(`/metrics/${selectedMetricCode}/catalog`, {
        method: "PATCH",
        token,
        body: JSON.stringify({ name: metricName, description: metricDesc, formula: metricFormula, unit: metricUnit }),
      });
      await loadAll(token);
    } catch (err) {
      setError((err as Error).message);
    }
  }

  async function readAlert(alertId: string) {
    if (!token) return;
    try {
      await api(`/alerts/${alertId}/read`, { method: "PATCH", token, body: JSON.stringify({}) });
      await loadAll(token);
    } catch (err) {
      setError((err as Error).message);
    }
  }

  async function updateTaskStatus(taskId: string, status: TaskItem["status"]) {
    if (!token) return;
    try {
      await api(`/process-tasks/${taskId}/status`, { method: "PATCH", token, body: JSON.stringify({ status }) });
      await loadAll(token);
    } catch (err) {
      setError((err as Error).message);
    }
  }

  async function createTicket(e: FormEvent) {
    e.preventDefault();
    if (!token) return;
    try {
      await api("/tickets", {
        method: "POST",
        token,
        body: JSON.stringify({ title: ticketTitle, description: ticketDescription, priority: ticketPriority }),
      });
      setTicketTitle("");
      setTicketDescription("");
      await loadAll(token);
    } catch (err) {
      setError((err as Error).message);
    }
  }

  async function updateTicketStatus(ticketId: string, status: TicketItem["status"]) {
    if (!token) return;
    try {
      await api(`/tickets/${ticketId}/status`, { method: "PATCH", token, body: JSON.stringify({ status }) });
      await loadAll(token);
    } catch (err) {
      setError((err as Error).message);
    }
  }

  async function addComment(e: FormEvent) {
    e.preventDefault();
    if (!token || !selectedTicketId || !newComment.trim()) return;
    try {
      await api(`/tickets/${selectedTicketId}/comments`, {
        method: "POST",
        token,
        body: JSON.stringify({ message: newComment.trim() }),
      });
      setNewComment("");
      await loadComments(token, selectedTicketId);
    } catch (err) {
      setError((err as Error).message);
    }
  }

  async function exportCsv() {
    if (!token) return;
    try {
      const res = await fetch(`${API_BASE}/reports/metrics.csv`, { headers: { Authorization: `Bearer ${token}` } });
      if (!res.ok) throw new Error(`Export failed ${res.status}`);
      const blob = await res.blob();
      const url = URL.createObjectURL(blob);
      const a = document.createElement("a");
      a.href = url;
      a.download = "metrics_report.csv";
      a.click();
      URL.revokeObjectURL(url);
    } catch (err) {
      setError((err as Error).message);
    }
  }

  const openTickets = tickets.filter((ticket) => ticket.status === "open");
  const progressTickets = tickets.filter((ticket) => ticket.status === "in_progress");
  const doneTickets = tickets.filter((ticket) => ticket.status === "done");

  function statusCell(items: TicketItem[], nextStatus: TicketItem["status"], title: string) {
    return (
      <div className="kanban-col">
        <h4 className="kanban-title">{title}</h4>
        {items.map((ticket) => (
          <div key={ticket.id} className={cls("ticket-card", selectedTicketId === ticket.id && "active")}>
            <button className="link-btn" onClick={() => setSelectedTicketId(ticket.id)}>
              {ticket.title}
            </button>
            <small>
              {ticket.priority} · {ticket.author}
            </small>
            <p>{ticket.description}</p>
            {ticket.status !== nextStatus ? (
              <button className="mini" onClick={() => updateTicketStatus(ticket.id, nextStatus)}>
                {nextStatus}
              </button>
            ) : null}
          </div>
        ))}
      </div>
    );
  }

  const languageControls = (
    <div className="toolbar-row">
      <div className="pill-group" role="group" aria-label={t.lang}>
        <span className="control-icon" title={t.lang}>
          <Globe size={15} />
        </span>
        {(["ru", "en", "zh"] as Lang[]).map((code) => (
          <button
            key={code}
            type="button"
            className={cls("pill-btn", lang === code && "active")}
            onClick={() => setLang(code)}
            aria-label={`${t.lang}: ${langLabel(code)}`}
          >
            {langLabel(code)}
          </button>
        ))}
      </div>
      <div className="pill-group" role="group" aria-label={t.theme}>
        <button
          type="button"
          className={cls("icon-btn", theme === "light" && "active")}
          onClick={() => setTheme("light")}
          title={t.light}
        >
          <Sun size={16} />
        </button>
        <button
          type="button"
          className={cls("icon-btn", theme === "dark" && "active")}
          onClick={() => setTheme("dark")}
          title={t.dark}
        >
          <Moon size={16} />
        </button>
      </div>
    </div>
  );

  if (!token || !user) {
    return (
      <div className="login-wrap">
        <form className="panel login-panel" onSubmit={doLogin}>
          {languageControls}
          <h1>{appName}</h1>
          <p className="muted">{t.subtitle}</p>
          <p>{t.demo}</p>
          <label>{t.email}</label>
          <input value={email} onChange={(e) => setEmail(e.target.value)} />
          <label>{t.password}</label>
          <input type="password" value={password} onChange={(e) => setPassword(e.target.value)} />
          <button disabled={loading}>{loading ? t.loggingIn : t.login}</button>
          {error ? <div className="error">{error}</div> : null}
        </form>
      </div>
    );
  }

  return (
    <div className="app">
      <header className="panel topbar">
        <div>
          <h1>{appName}</h1>
          <p className="muted">{t.subtitle}</p>
        </div>
        <div className="toolbar-row top-actions">
          {languageControls}
          <button className="secondary-btn" onClick={exportCsv}>
            <Download size={15} />
            {t.exportCsv}
          </button>
          <button className="secondary-btn" onClick={logout}>
            <LogOut size={15} />
            {t.logout}
          </button>
        </div>
      </header>

      {error ? <div className="error panel">{error}</div> : null}

      <section className="kpi-grid">
        <article className="panel kpi-card">
          <span className="kpi-icon">
            <ListChecks size={16} />
          </span>
          <h3>{t.tasks}</h3>
          <strong>{myDay?.tasksToday ?? 0}</strong>
        </article>
        <article className="panel kpi-card">
          <span className="kpi-icon">
            <AlertTriangle size={16} />
          </span>
          <h3>{t.overdue}</h3>
          <strong>{myDay?.overdueTasks ?? 0}</strong>
        </article>
        <article className="panel kpi-card">
          <span className="kpi-icon">
            <Ticket size={16} />
          </span>
          <h3>{t.openTickets}</h3>
          <strong>{myDay?.openTickets ?? 0}</strong>
        </article>
        <article className="panel kpi-card">
          <span className="kpi-icon">
            <Bell size={16} />
          </span>
          <h3>{t.unreadAlerts}</h3>
          <strong>{myDay?.unreadAlerts ?? 0}</strong>
        </article>
      </section>

      <section className="grid two">
        <article className="panel">
          <h2 className="section-head">
            <BarChart3 size={18} />
            {t.planFact}
          </h2>
          <div className="table-wrap">
            <table>
              <thead>
                <tr>
                  <th>{t.product}</th>
                  <th>{t.metric}</th>
                  <th>{t.plan}</th>
                  <th>{t.fact}</th>
                  <th>{t.delta}</th>
                </tr>
              </thead>
              <tbody>
                {planFact.map((item) => {
                  const delta = item.fact - item.plan;
                  return (
                    <tr key={`${item.productName}-${item.metricCode}`}>
                      <td>{item.productName}</td>
                      <td>{item.metricCode}</td>
                      <td>{item.plan.toFixed(2)}</td>
                      <td>{item.fact.toFixed(2)}</td>
                      <td className={delta >= 0 ? "positive" : "negative"}>{delta.toFixed(2)}</td>
                    </tr>
                  );
                })}
              </tbody>
            </table>
          </div>
        </article>

        <article className="panel">
          <h2 className="section-head">
            <Bell size={18} />
            {t.alerts}
          </h2>
          <div className="list">
            {alerts.map((alert) => (
              <div key={alert.id} className={cls("alert-item", alert.isRead && "read")}>
                <div>
                  <strong>{alert.severity}</strong>
                  <p>{alert.message}</p>
                </div>
                {!alert.isRead ? (
                  <button className="mini" onClick={() => readAlert(alert.id)}>
                    {t.markRead}
                  </button>
                ) : null}
              </div>
            ))}
          </div>
        </article>
      </section>

      <section className="grid two">
        <article className="panel">
          <h2 className="section-head">
            <Database size={18} />
            {t.metricCatalog}
          </h2>
          <div className="stack">
            <select value={selectedMetricCode} onChange={(e) => setSelectedMetricCode(e.target.value)}>
              {catalog.map((metric) => (
                <option key={metric.code} value={metric.code}>
                  {metric.code}
                </option>
              ))}
            </select>
            <input value={metricName} onChange={(e) => setMetricName(e.target.value)} placeholder={t.title} />
            <textarea value={metricDesc} onChange={(e) => setMetricDesc(e.target.value)} placeholder={t.description} />
            <input value={metricFormula} onChange={(e) => setMetricFormula(e.target.value)} placeholder="Formula" />
            <input value={metricUnit} onChange={(e) => setMetricUnit(e.target.value)} placeholder="Unit" />
            <button onClick={saveMetric}>{t.saveMetric}</button>
          </div>
        </article>

        <article className="panel">
          <h2 className="section-head">
            <Upload size={18} />
            {t.importCenter}
          </h2>
          <div className="stack">
            <label>{t.importRows}</label>
            <textarea rows={10} value={importText} onChange={(e) => setImportText(e.target.value)} />
            <button onClick={runImport}>{t.runImport}</button>
          </div>
          <h3 className="sub-head">
            <History size={16} />
            {t.importHistory}
          </h3>
          <div className="table-wrap">
            <table>
              <thead>
                <tr>
                  <th>{t.source}</th>
                  <th>{t.status}</th>
                  <th>{t.rows}</th>
                  <th>{t.errorLabel}</th>
                </tr>
              </thead>
              <tbody>
                {imports.map((item) => (
                  <tr key={item.id}>
                    <td>{item.source}</td>
                    <td>{item.status}</td>
                    <td>
                      {item.rowsLoaded}/{item.rowsTotal}
                    </td>
                    <td>{item.errorMessage}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        </article>
      </section>

      <section className="grid two">
        <article className="panel">
          <h2 className="section-head">
            <ClipboardList size={18} />
            {t.processes}
          </h2>
          <div className="table-wrap">
            <table>
              <thead>
                <tr>
                  <th>{t.task}</th>
                  <th>{t.owner}</th>
                  <th>{t.due}</th>
                  <th>{t.status}</th>
                </tr>
              </thead>
              <tbody>
                {tasks.map((task) => (
                  <tr key={task.id}>
                    <td>{task.title}</td>
                    <td>{task.ownerRole}</td>
                    <td>{new Date(task.dueAt).toLocaleDateString()}</td>
                    <td>
                      <select value={task.status} onChange={(e) => updateTaskStatus(task.id, e.target.value as TaskItem["status"])}>
                        <option value="todo">todo</option>
                        <option value="in_progress">in_progress</option>
                        <option value="done">done</option>
                      </select>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        </article>

        <article className="panel">
          <h2 className="section-head">
            <Kanban size={18} />
            {t.tickets}
          </h2>
          <form className="stack" onSubmit={createTicket}>
            <input placeholder={t.title} value={ticketTitle} onChange={(e) => setTicketTitle(e.target.value)} required />
            <textarea
              placeholder={t.description}
              value={ticketDescription}
              onChange={(e) => setTicketDescription(e.target.value)}
              required
            />
            <select value={ticketPriority} onChange={(e) => setTicketPriority(e.target.value as "low" | "medium" | "high")}>
              <option value="low">low</option>
              <option value="medium">medium</option>
              <option value="high">high</option>
            </select>
            <button type="submit">{t.createTicket}</button>
          </form>
          <div className="kanban">
            {statusCell(openTickets, "in_progress", t.open)}
            {statusCell(progressTickets, "done", t.inProgress)}
            {statusCell(doneTickets, "done", t.done)}
          </div>
        </article>
      </section>

      <section className="panel">
        <h2 className="section-head">
          <MessageSquare size={18} />
          {t.comments}
        </h2>
        <div className="stack">
          <select value={selectedTicketId} onChange={(e) => setSelectedTicketId(e.target.value)}>
            {tickets.map((ticket) => (
              <option key={ticket.id} value={ticket.id}>
                {ticket.title}
              </option>
            ))}
          </select>
          <div className="list comments-list">
            {comments.map((comment) => (
              <div key={comment.id} className="comment-item">
                <strong>{comment.author}</strong>
                <p>{comment.message}</p>
              </div>
            ))}
          </div>
          <form className="stack" onSubmit={addComment}>
            <textarea value={newComment} onChange={(e) => setNewComment(e.target.value)} placeholder={t.addComment} />
            <button type="submit">{t.addComment}</button>
          </form>
        </div>
      </section>
    </div>
  );
}

