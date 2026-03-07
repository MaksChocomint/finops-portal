import type { FormEvent } from "react";
import { MessageSquare } from "lucide-react";
import type { CommentItem, TicketItem } from "@/entities/finops/model/types";
import { UiButton, UiPanel, UiSectionTitle, UiSelect, UiTextarea } from "@/shared/ui";

type Props = {
  t: Record<string, string>;
  tickets: TicketItem[];
  comments: CommentItem[];
  selectedTicketId: string;
  newComment: string;
  onSelectedTicketChange: (value: string) => void;
  onNewCommentChange: (value: string) => void;
  onAddComment: (event: FormEvent) => Promise<void> | void;
};

export function CommentsSection({
  t,
  tickets,
  comments,
  selectedTicketId,
  newComment,
  onSelectedTicketChange,
  onNewCommentChange,
  onAddComment,
}: Props) {
  return (
    <UiPanel as="section">
      <UiSectionTitle icon={<MessageSquare size={18} />}>{t.comments}</UiSectionTitle>
      <div className="stack">
        <UiSelect value={selectedTicketId} onChange={(event) => onSelectedTicketChange(event.target.value)}>
          {tickets.map((ticket) => (
            <option key={ticket.id} value={ticket.id}>
              {ticket.title}
            </option>
          ))}
        </UiSelect>
        <div className="list comments-list">
          {comments.map((comment) => (
            <div key={comment.id} className="comment-item">
              <strong>{comment.author}</strong>
              <p>{comment.message}</p>
            </div>
          ))}
        </div>
        <form className="stack" onSubmit={onAddComment}>
          <UiTextarea value={newComment} onChange={(event) => onNewCommentChange(event.target.value)} placeholder={t.addComment} />
          <UiButton type="submit">{t.addComment}</UiButton>
        </form>
      </div>
    </UiPanel>
  );
}
