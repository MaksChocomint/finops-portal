import { Download, LogOut } from "lucide-react";
import type { Lang, Theme } from "@/entities/finops/model/types";
import { LanguageThemeControls } from "@/features/preferences/ui/language-theme-controls";
import { APP_NAME } from "@/shared/config/app";
import { UiButton, UiPanel } from "@/shared/ui";

type Props = {
  lang: Lang;
  theme: Theme;
  t: Record<string, string>;
  onLangChange: (lang: Lang) => void;
  onThemeChange: (theme: Theme) => void;
  onExportCsv: () => Promise<void> | void;
  onLogout: () => void;
};

export function DashboardTopbar({
  lang,
  theme,
  t,
  onLangChange,
  onThemeChange,
  onExportCsv,
  onLogout,
}: Props) {
  return (
    <UiPanel className="topbar" as="header">
      <div>
        <h1>{APP_NAME}</h1>
        <p className="muted">{t.subtitle}</p>
      </div>
      <div className="toolbar-row top-actions">
        <LanguageThemeControls
          lang={lang}
          theme={theme}
          t={t}
          onLangChange={onLangChange}
          onThemeChange={onThemeChange}
        />
        <UiButton variant="secondary" icon={<Download size={15} />} onClick={onExportCsv}>
          {t.exportCsv}
        </UiButton>
        <UiButton variant="secondary" icon={<LogOut size={15} />} onClick={onLogout}>
          {t.logout}
        </UiButton>
      </div>
    </UiPanel>
  );
}
