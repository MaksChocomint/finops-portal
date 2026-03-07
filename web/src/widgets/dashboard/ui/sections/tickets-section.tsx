import type { FormEvent } from "react";
import { Kanban } from "lucide-react";
import type { TicketItem } from "@/entities/finops/model/types";
import { UiButton, UiInput, UiPanel, UiSectionTitle, UiSelect, UiTextarea } from "@/shared/ui";
import { TicketColumn } from "@/widgets/dashboard/ui/components/ticket-column";

type Props = {
  t: Record<string, string>;
  ticketTitle: string;
  ticketDescription: string;
  ticketPriority: "low" | "medium" | "high";
  selectedTicketId: string;
  openTickets: TicketItem[];
  progressTickets: TicketItem[];
  doneTickets: TicketItem[];
  onTicketTitleChange: (value: string) => void;
  onTicketDescriptionChange: (value: string) => void;
  onTicketPriorityChange: (value: "low" | "medium" | "high") => void;
  onSelectedTicketChange: (id: string) => void;
  onCreateTicket: (event: FormEvent) => Promise<void> | void;
  onTicketStatusChange: (ticketId: string, status: TicketItem["status"]) => Promise<void> | void;
};

export function TicketsSection(props: Props) {
  const {
    t,
    ticketTitle,
    ticketDescription,
    ticketPriority,
    selectedTicketId,
    openTickets,
    progressTickets,
    doneTickets,
    onTicketTitleChange,
    onTicketDescriptionChange,
    onTicketPriorityChange,
    onSelectedTicketChange,
    onCreateTicket,
    onTicketStatusChange,
  } = props;

  return (
    <UiPanel>
      <UiSectionTitle icon={<Kanban size={18} />}>{t.tickets}</UiSectionTitle>
      <form className="stack" onSubmit={onCreateTicket}>
        <UiInput placeholder={t.title} value={ticketTitle} onChange={(event) => onTicketTitleChange(event.target.value)} required />
        <UiTextarea placeholder={t.description} value={ticketDescription} onChange={(event) => onTicketDescriptionChange(event.target.value)} required />
        <UiSelect value={ticketPriority} onChange={(event) => onTicketPriorityChange(event.target.value as "low" | "medium" | "high")}> 
          <option value="low">low</option>
          <option value="medium">medium</option>
          <option value="high">high</option>
        </UiSelect>
        <UiButton type="submit">{t.createTicket}</UiButton>
      </form>
      <div className="kanban">
        <TicketColumn title={t.open} items={openTickets} selectedTicketId={selectedTicketId} nextStatus="in_progress" onSelectedTicketChange={onSelectedTicketChange} onTicketStatusChange={onTicketStatusChange} />
        <TicketColumn title={t.inProgress} items={progressTickets} selectedTicketId={selectedTicketId} nextStatus="done" onSelectedTicketChange={onSelectedTicketChange} onTicketStatusChange={onTicketStatusChange} />
        <TicketColumn title={t.done} items={doneTickets} selectedTicketId={selectedTicketId} nextStatus="done" onSelectedTicketChange={onSelectedTicketChange} onTicketStatusChange={onTicketStatusChange} />
      </div>
    </UiPanel>
  );
}
