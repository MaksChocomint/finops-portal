import type { FormEvent } from "react";
import type { Lang, Theme } from "@/entities/finops/model/types";
import { LanguageThemeControls } from "@/features/preferences/ui/language-theme-controls";
import { APP_NAME } from "@/shared/config/app";
import { UiButton, UiInput, UiLabel, UiPanel } from "@/shared/ui";

type Props = {
  lang: Lang;
  theme: Theme;
  t: Record<string, string>;
  email: string;
  password: string;
  loading: boolean;
  error: string;
  onLangChange: (lang: Lang) => void;
  onThemeChange: (theme: Theme) => void;
  onEmailChange: (email: string) => void;
  onPasswordChange: (password: string) => void;
  onSubmit: (event: FormEvent) => Promise<void> | void;
};

export function LoginPanel(props: Props) {
  const {
    lang,
    theme,
    t,
    email,
    password,
    loading,
    error,
    onLangChange,
    onThemeChange,
    onEmailChange,
    onPasswordChange,
    onSubmit,
  } = props;

  return (
    <div className="login-wrap">
      <UiPanel className="login-panel" onSubmit={onSubmit} as="form">
        <LanguageThemeControls
          lang={lang}
          theme={theme}
          t={t}
          onLangChange={onLangChange}
          onThemeChange={onThemeChange}
        />
        <h1>{APP_NAME}</h1>
        <p className="muted">{t.subtitle}</p>
        <p>{t.demo}</p>

        <UiLabel>{t.email}</UiLabel>
        <UiInput value={email} onChange={(event) => onEmailChange(event.target.value)} />

        <UiLabel>{t.password}</UiLabel>
        <UiInput type="password" value={password} onChange={(event) => onPasswordChange(event.target.value)} />

        <UiButton disabled={loading}>{loading ? t.loggingIn : t.login}</UiButton>
        {error ? <div className="error">{error}</div> : null}
      </UiPanel>
    </div>
  );
}
