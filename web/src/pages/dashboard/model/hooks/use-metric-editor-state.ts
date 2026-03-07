import { useEffect, useMemo, useState } from "react";
import type { MetricCatalogItem } from "@/entities/finops/model/types";

export function useMetricEditorState(catalog: MetricCatalogItem[]) {
  const [selectedMetricCode, setSelectedMetricCode] = useState("");
  const [metricName, setMetricName] = useState("");
  const [metricDesc, setMetricDesc] = useState("");
  const [metricFormula, setMetricFormula] = useState("");
  const [metricUnit, setMetricUnit] = useState("");

  const selectedMetric = useMemo(
    () => catalog.find((metric) => metric.code === selectedMetricCode) ?? null,
    [catalog, selectedMetricCode],
  );

  useEffect(() => {
    if (!selectedMetric) return;
    setMetricName(selectedMetric.name);
    setMetricDesc(selectedMetric.description);
    setMetricFormula(selectedMetric.formula);
    setMetricUnit(selectedMetric.unit);
  }, [selectedMetric]);

  return {
    selectedMetricCode,
    setSelectedMetricCode,
    metricName,
    setMetricName,
    metricDesc,
    setMetricDesc,
    metricFormula,
    setMetricFormula,
    metricUnit,
    setMetricUnit,
  };
}
