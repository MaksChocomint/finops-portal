import { BarChart3 } from "lucide-react";
import type { PlanFactItem } from "@/entities/finops/model/types";
import { UiPanel, UiSectionTitle } from "@/shared/ui";

type Props = {
  t: Record<string, string>;
  planFact: PlanFactItem[];
};

export function PlanFactSection({ t, planFact }: Props) {
  return (
    <UiPanel>
      <UiSectionTitle icon={<BarChart3 size={18} />}>{t.planFact}</UiSectionTitle>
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
    </UiPanel>
  );
}
