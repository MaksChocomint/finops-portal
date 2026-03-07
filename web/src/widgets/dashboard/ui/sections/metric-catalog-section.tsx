import { Database } from "lucide-react";
import type { MetricCatalogItem } from "@/entities/finops/model/types";
import { UiButton, UiInput, UiPanel, UiSectionTitle, UiSelect, UiTextarea } from "@/shared/ui";

type Props = {
  t: Record<string, string>;
  catalog: MetricCatalogItem[];
  selectedMetricCode: string;
  metricName: string;
  metricDesc: string;
  metricFormula: string;
  metricUnit: string;
  onMetricCodeChange: (code: string) => void;
  onMetricNameChange: (value: string) => void;
  onMetricDescChange: (value: string) => void;
  onMetricFormulaChange: (value: string) => void;
  onMetricUnitChange: (value: string) => void;
  onSaveMetric: () => Promise<void> | void;
};

export function MetricCatalogSection({
  t,
  catalog,
  selectedMetricCode,
  metricName,
  metricDesc,
  metricFormula,
  metricUnit,
  onMetricCodeChange,
  onMetricNameChange,
  onMetricDescChange,
  onMetricFormulaChange,
  onMetricUnitChange,
  onSaveMetric,
}: Props) {
  return (
    <UiPanel>
      <UiSectionTitle icon={<Database size={18} />}>{t.metricCatalog}</UiSectionTitle>
      <div className="stack">
        <UiSelect value={selectedMetricCode} onChange={(event) => onMetricCodeChange(event.target.value)}>
          {catalog.map((metric) => (
            <option key={metric.code} value={metric.code}>
              {metric.code}
            </option>
          ))}
        </UiSelect>
        <UiInput value={metricName} onChange={(event) => onMetricNameChange(event.target.value)} placeholder={t.title} />
        <UiTextarea value={metricDesc} onChange={(event) => onMetricDescChange(event.target.value)} placeholder={t.description} />
        <UiInput value={metricFormula} onChange={(event) => onMetricFormulaChange(event.target.value)} placeholder="Formula" />
        <UiInput value={metricUnit} onChange={(event) => onMetricUnitChange(event.target.value)} placeholder="Unit" />
        <UiButton onClick={onSaveMetric}>{t.saveMetric}</UiButton>
      </div>
    </UiPanel>
  );
}
