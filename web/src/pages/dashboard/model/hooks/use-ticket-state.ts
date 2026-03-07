import { useState } from "react";

export function useTicketState() {
  const [ticketTitle, setTicketTitle] = useState("");
  const [ticketDescription, setTicketDescription] = useState("");
  const [ticketPriority, setTicketPriority] = useState<"low" | "medium" | "high">("medium");
  const [selectedTicketId, setSelectedTicketId] = useState("");
  const [newComment, setNewComment] = useState("");

  return {
    ticketTitle,
    setTicketTitle,
    ticketDescription,
    setTicketDescription,
    ticketPriority,
    setTicketPriority,
    selectedTicketId,
    setSelectedTicketId,
    newComment,
    setNewComment,
  };
}
