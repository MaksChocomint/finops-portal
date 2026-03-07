import { History, Upload } from "lucide-react";
import type { ImportItem } from "@/entities/finops/model/types";
import { UiButton, UiLabel, UiPanel, UiSectionTitle, UiTextarea } from "@/shared/ui";

type Props = {
  t: Record<string, string>;
  imports: ImportItem[];
  importText: string;
  onImportTextChange: (value: string) => void;
  onRunImport: () => Promise<void> | void;
};

export function ImportCenterSection({
  t,
  imports,
  importText,
  onImportTextChange,
  onRunImport,
}: Props) {
  return (
    <UiPanel>
      <UiSectionTitle icon={<Upload size={18} />}>{t.importCenter}</UiSectionTitle>
      <div className="stack">
        <UiLabel>{t.importRows}</UiLabel>
        <UiTextarea rows={10} value={importText} onChange={(event) => onImportTextChange(event.target.value)} />
        <UiButton onClick={onRunImport}>{t.runImport}</UiButton>
      </div>
      <UiSectionTitle icon={<History size={16} />} className="sub-head" as="h3">
        {t.importHistory}
      </UiSectionTitle>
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
                <td>{item.rowsLoaded}/{item.rowsTotal}</td>
                <td>{item.errorMessage}</td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </UiPanel>
  );
}
