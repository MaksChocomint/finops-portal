import { Globe, Moon, Sun } from "lucide-react";
import type { Lang, Theme } from "@/entities/finops/model/types";
import { langLabel } from "@/shared/i18n/translations";
import { cls } from "@/shared/lib/cls";
import { UiButton } from "@/shared/ui";

type Props = {
  lang: Lang;
  theme: Theme;
  t: Record<string, string>;
  onLangChange: (lang: Lang) => void;
  onThemeChange: (theme: Theme) => void;
};

export function LanguageThemeControls({
  lang,
  theme,
  t,
  onLangChange,
  onThemeChange,
}: Props) {
  return (
    <div className="toolbar-row">
      <div className="pill-group" role="group" aria-label={t.lang}>
        <span className="control-icon" title={t.lang}>
          <Globe size={15} />
        </span>
        {(["ru", "en", "zh"] as Lang[]).map((code) => (
          <UiButton
            key={code}
            type="button"
            className={cls("pill-btn", lang === code && "active")}
            onClick={() => onLangChange(code)}
            aria-label={`${t.lang}: ${langLabel(code)}`}
          >
            {langLabel(code)}
          </UiButton>
        ))}
      </div>
      <div className="pill-group" role="group" aria-label={t.theme}>
        <UiButton
          type="button"
          className={cls("icon-btn", theme === "light" && "active")}
          onClick={() => onThemeChange("light")}
          title={t.light}
        >
          <Sun size={16} />
        </UiButton>
        <UiButton
          type="button"
          className={cls("icon-btn", theme === "dark" && "active")}
          onClick={() => onThemeChange("dark")}
          title={t.dark}
        >
          <Moon size={16} />
        </UiButton>
      </div>
    </div>
  );
}
