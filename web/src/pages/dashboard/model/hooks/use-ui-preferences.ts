import { useEffect, useMemo, useState } from "react";
import type { Lang, Theme } from "@/entities/finops/model/types";
import { tx } from "@/shared/i18n/translations";

export function useUiPreferences() {
  const [lang, setLang] = useState<Lang>(() => (localStorage.getItem("lang") as Lang) || "ru");
  const [theme, setTheme] = useState<Theme>(() => (localStorage.getItem("theme") as Theme) || "light");

  useEffect(() => {
    localStorage.setItem("lang", lang);
  }, [lang]);

  useEffect(() => {
    localStorage.setItem("theme", theme);
    document.documentElement.setAttribute("data-theme", theme);
  }, [theme]);

  const t = useMemo(() => tx[lang], [lang]);

  return { lang, setLang, theme, setTheme, t };
}
