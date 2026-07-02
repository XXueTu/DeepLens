"use client";

import { useMessage } from "@assistant-ui/react";
import { Brain } from "lucide-react";

/**
 * Renders a subtle "thinking" indicator inside an assistant-ui Thread message
 * when the backend emits a thinking step event.
 */
export function AgentStepRenderer() {
  const message = useMessage();
  const step = (message?.metadata as any)?.custom?.step;

  if (step === "thinking") {
    return (
      <div className="flex items-center gap-2 text-sm text-muted-foreground animate-pulse">
        <Brain className="w-4 h-4" />
        <span>思考中…</span>
      </div>
    );
  }
  return null;
}
