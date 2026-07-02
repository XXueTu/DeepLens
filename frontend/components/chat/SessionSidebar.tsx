"use client";

import { useEffect, useState } from "react";
import { Plus, MessageSquare, Trash2 } from "lucide-react";

export type Session = {
  id: string;
  agent_id: string;
  title?: string;
  updated_at?: string;
};

export type Agent = {
  id: string;
  name: string;
  description?: string;
};

export function SessionSidebar({
  agentId,
  onSelectSession,
  onSelectAgent,
}: {
  agentId: string;
  onSelectSession: (id: string) => void;
  onSelectAgent: (id: string) => void;
}) {
  const [sessions, setSessions] = useState<Session[]>([]);
  const [agents, setAgents] = useState<Agent[]>([]);

  useEffect(() => {
    fetch("/api/v1/sessions?user_id=anonymous")
      .then((r) => r.json())
      .then((data) => setSessions(data.sessions || []));
    fetch("/api/v1/agents")
      .then((r) => r.json())
      .then((data) => {
        const list = data.agents || [];
        setAgents(list);
        if (list.length > 0 && agentId === "default-agent") {
          onSelectAgent(list[0].id || "");
        }
      });
  }, []);

  const createSession = async () => {
    const res = await fetch("/api/v1/sessions", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ agent_id: agentId, user_id: "anonymous" }),
    });
    const sess = await res.json();
    setSessions((prev) => [sess, ...prev]);
    onSelectSession(sess.id);
  };

  const deleteSession = async (id: string) => {
    await fetch(`/api/v1/sessions/${id}`, { method: "DELETE" });
    setSessions((prev) => prev.filter((s) => s.id !== id));
  };

  return (
    <aside className="w-64 border-r bg-muted/20 flex flex-col">
      <div className="p-4 border-b">
        <h2 className="text-sm font-semibold mb-2">Agents</h2>
        <select
          className="w-full text-sm border rounded px-2 py-1 bg-background"
          value={agentId}
          onChange={(e) => onSelectAgent(e.target.value)}
        >
          {agents.map((a) => (
            <option key={a.id} value={a.id}>
              {a.name}
            </option>
          ))}
        </select>
      </div>

      <div className="p-4 border-b flex items-center justify-between">
        <h2 className="text-sm font-semibold">Sessions</h2>
        <button
          onClick={createSession}
          className="p-1 hover:bg-muted rounded"
          title="New session"
        >
          <Plus className="w-4 h-4" />
        </button>
      </div>

      <div className="flex-1 overflow-auto">
        {sessions.map((s) => (
          <div
            key={s.id}
            className="flex items-center justify-between px-4 py-2 hover:bg-muted cursor-pointer group"
            onClick={() => onSelectSession(s.id)}
          >
            <div className="flex items-center gap-2 overflow-hidden">
              <MessageSquare className="w-4 h-4 shrink-0" />
              <span className="text-sm truncate">
                {s.title || s.id.slice(0, 8)}
              </span>
            </div>
            <button
              onClick={(e) => {
                e.stopPropagation();
                deleteSession(s.id);
              }}
              className="opacity-0 group-hover:opacity-100 p-1 hover:text-destructive"
            >
              <Trash2 className="w-3 h-3" />
            </button>
          </div>
        ))}
      </div>
    </aside>
  );
}
