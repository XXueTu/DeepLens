"use client";

import { useState } from "react";
import Link from "next/link";
import { SessionSidebar } from "@/components/chat/SessionSidebar";
import { AgentThread } from "@/components/chat/AgentThread";

export default function Home() {
  const [agentId, setAgentId] = useState("default-agent");
  const [sessionId, setSessionId] = useState<string | undefined>(undefined);

  return (
    <div className="flex h-screen bg-background">
      <SessionSidebar
        agentId={agentId}
        onSelectSession={setSessionId}
        onSelectAgent={setAgentId}
      />
      <main className="flex-1 flex flex-col">
        <header className="border-b px-4 py-3 flex items-center justify-between">
          <h1 className="font-semibold">DeepLens Agent</h1>
          <div className="flex items-center gap-4">
            <Link href="/agents" className="text-sm text-primary hover:underline">
              Manage Agents
            </Link>
            <span className="text-xs text-muted-foreground">
              {sessionId ? `Session: ${sessionId.slice(0, 8)}` : "New session"}
            </span>
          </div>
        </header>
        <AgentThread agentId={agentId} sessionId={sessionId} />
      </main>
    </div>
  );
}
