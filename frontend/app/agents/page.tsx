"use client";

import { useEffect, useState } from "react";
import Link from "next/link";
import { listAgents, deleteAgent, type Agent } from "@/lib/api";
import { Plus, Trash2 } from "lucide-react";

export default function AgentsPage() {
  const [agents, setAgents] = useState<Agent[]>([]);

  useEffect(() => {
    listAgents().then(setAgents);
  }, []);

  const handleDelete = async (id: string) => {
    await deleteAgent(id);
    setAgents((prev) => prev.filter((a) => a.id !== id));
  };

  return (
    <div className="max-w-4xl mx-auto p-6">
      <div className="flex items-center justify-between mb-6">
        <h1 className="text-2xl font-bold">Agents</h1>
        <Link
          href="/agents/new"
          className="flex items-center gap-2 px-4 py-2 bg-primary text-primary-foreground rounded-md text-sm"
        >
          <Plus className="w-4 h-4" />
          New Agent
        </Link>
      </div>

      <div className="grid gap-4">
        {agents.map((agent) => (
          <div
            key={agent.id}
            className="border rounded-lg p-4 flex items-start justify-between hover:border-primary transition-colors"
          >
            <Link href={`/agents/${agent.id}`} className="flex-1">
              <h2 className="font-semibold">{agent.name}</h2>
              <p className="text-sm text-muted-foreground">{agent.description}</p>
              <div className="mt-2 flex gap-2 text-xs">
                <span className="bg-muted px-2 py-1 rounded">{agent.llm?.provider}</span>
                <span className="bg-muted px-2 py-1 rounded">{agent.llm?.model}</span>
                <span className="bg-muted px-2 py-1 rounded">{agent.tools?.length || 0} tools</span>
              </div>
            </Link>
            <button
              onClick={() => agent.id && handleDelete(agent.id)}
              className="p-2 text-muted-foreground hover:text-destructive"
            >
              <Trash2 className="w-4 h-4" />
            </button>
          </div>
        ))}
      </div>
    </div>
  );
}
