import { ClipboardList } from "lucide-react";
import type { TaskItem } from "@/entities/finops/model/types";
import { UiPanel, UiSectionTitle, UiSelect } from "@/shared/ui";

type Props = {
  t: Record<string, string>;
  tasks: TaskItem[];
  onTaskStatusChange: (taskId: string, status: TaskItem["status"]) => Promise<void> | void;
};

export function ProcessTasksSection({ t, tasks, onTaskStatusChange }: Props) {
  return (
    <UiPanel>
      <UiSectionTitle icon={<ClipboardList size={18} />}>{t.processes}</UiSectionTitle>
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
                  <UiSelect value={task.status} onChange={(event) => onTaskStatusChange(task.id, event.target.value as TaskItem["status"])}>
                    <option value="todo">todo</option>
                    <option value="in_progress">in_progress</option>
                    <option value="done">done</option>
                  </UiSelect>
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </UiPanel>
  );
}
