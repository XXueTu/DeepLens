"use client";

import {
  AssistantRuntimeProvider,
  useLocalRuntime,
} from "@assistant-ui/react";
import { Thread } from "@assistant-ui/react-ui";
import { AgentRuntime } from "@/lib/runtime";

export function AgentThread({
  agentId,
  sessionId,
}: {
  agentId: string;
  sessionId?: string;
}) {
  const runtime = useLocalRuntime(new AgentRuntime({ agentId, sessionId }));

  return (
    <AssistantRuntimeProvider runtime={runtime}>
      <div className="flex-1 overflow-hidden p-4">
        <Thread />
      </div>
    </AssistantRuntimeProvider>
  );
}
