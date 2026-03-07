import type { TicketItem } from "@/entities/finops/model/types";
import { cls } from "@/shared/lib/cls";
import { UiButton } from "@/shared/ui";

type Props = {
  title: string;
  items: TicketItem[];
  selectedTicketId: string;
  nextStatus: TicketItem["status"];
  onSelectedTicketChange: (id: string) => void;
  onTicketStatusChange: (ticketId: string, status: TicketItem["status"]) => Promise<void> | void;
};

export function TicketColumn({
  title,
  items,
  selectedTicketId,
  nextStatus,
  onSelectedTicketChange,
  onTicketStatusChange,
}: Props) {
  return (
    <div className="kanban-col">
      <h4 className="kanban-title">{title}</h4>
      {items.map((ticket) => (
        <div key={ticket.id} className={cls("ticket-card", selectedTicketId === ticket.id && "active")}>
          <UiButton className="link-btn" onClick={() => onSelectedTicketChange(ticket.id)}>
            {ticket.title}
          </UiButton>
          <small>{ticket.priority} · {ticket.author}</small>
          <p>{ticket.description}</p>
          {ticket.status !== nextStatus ? (
            <UiButton size="sm" onClick={() => onTicketStatusChange(ticket.id, nextStatus)}>
              {nextStatus}
            </UiButton>
          ) : null}
        </div>
      ))}
    </div>
  );
}
