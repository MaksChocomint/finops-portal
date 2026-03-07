import { useDashboardPageModel } from "@/pages/dashboard/model/use-dashboard-page-model";
import { DashboardShell } from "@/widgets/dashboard/ui/dashboard-shell";
import { LoginPanel } from "@/widgets/login/ui/login-panel";

export function DashboardPage() {
  const model = useDashboardPageModel();

  if (!model.auth.token || !model.auth.user) {
    return (
      <LoginPanel
        lang={model.i18n.lang}
        theme={model.i18n.theme}
        t={model.i18n.t}
        email={model.login.email}
        password={model.login.password}
        loading={model.login.loading}
        error={model.data.error}
        onLangChange={model.i18n.setLang}
        onThemeChange={model.i18n.setTheme}
        onEmailChange={model.login.setEmail}
        onPasswordChange={model.login.setPassword}
        onSubmit={model.login.doLogin}
      />
    );
  }

  return (
    <DashboardShell
      i18n={model.i18n}
      data={model.data}
      metricEditor={model.metricEditor}
      importer={model.importer}
      tickets={model.tickets}
      actions={model.actions}
      onLogout={model.auth.logout}
    />
  );
}
