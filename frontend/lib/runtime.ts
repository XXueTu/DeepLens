import type {
  ChatModelAdapter,
  ChatModelRunOptions,
  ChatModelRunResult,
  ThreadAssistantMessagePart,
  ThreadUserMessage,
} from "@assistant-ui/react";

export type AgentStreamEvent =
  | { type: "thinking"; content: string }
  | { type: "tool_call"; id: string; name: string; input: unknown }
  | { type: "tool_result"; id: string; output: unknown; duration_ms: number }
  | { type: "final"; content: string }
  | { type: "error"; message: string };

export type AgentRuntimeConfig = {
  agentId: string;
  sessionId?: string;
};

/**
 * AgentRuntime implements assistant-ui's ChatModelAdapter by opening an SSE
 * connection to the Go backend and mapping each structured agent step event
 * into assistant-ui message parts.
 */
export class AgentRuntime implements ChatModelAdapter {
  constructor(private config: AgentRuntimeConfig) {}

  async *run({ messages, abortSignal }: ChatModelRunOptions): AsyncGenerator<ChatModelRunResult> {
    const lastUser = messages[messages.length - 1];
    if (lastUser?.role !== "user") {
      throw new Error("No user message found");
    }

    const text = textContent(lastUser);
    const response = await fetch(`/api/v1/agents/${this.config.agentId}/chat`, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({
        session_id: this.config.sessionId,
        message: text,
      }),
      signal: abortSignal,
    });

    if (!response.ok) {
      throw new Error(`Agent request failed: ${response.status}`);
    }

    const reader = response.body!.getReader();
    const decoder = new TextDecoder();
    let buffer = "";

    while (true) {
      const { value, done } = await reader.read();
      if (done) break;
      buffer += decoder.decode(value, { stream: true });
      const lines = buffer.split("\n");
      buffer = lines.pop() ?? "";
      for (const line of lines) {
        const event = parseSSELine(line);
        if (!event) continue;
        yield toAssistantUIResult(event);
      }
    }
  }
}

function textContent(msg: ThreadUserMessage): string {
  if (typeof msg.content === "string") return msg.content;
  return msg.content
    .filter((part): part is { type: "text"; text: string } => part.type === "text")
    .map((part) => part.text)
    .join("");
}

function parseSSELine(line: string): AgentStreamEvent | null {
  if (!line.startsWith("data:")) return null;
  try {
    return JSON.parse(line.slice(5).trim()) as AgentStreamEvent;
  } catch {
    return null;
  }
}

function toAssistantUIResult(event: AgentStreamEvent): ChatModelRunResult {
  switch (event.type) {
    case "thinking":
      return {
        content: [{ type: "reasoning", text: event.content }],
        metadata: { custom: { step: "thinking" } },
      };
    case "tool_call":
      return {
        content: [{ type: "text", text: `调用工具: ${event.name}` } as ThreadAssistantMessagePart],
        metadata: {
          custom: {
            step: "tool_call",
            toolCallId: event.id,
            toolCall: event,
          },
        },
      };
    case "tool_result":
      return {
        content: [{ type: "text", text: "工具返回" } as ThreadAssistantMessagePart],
        metadata: {
          custom: {
            step: "tool_result",
            toolCallId: event.id,
            toolResult: event,
          },
        },
      };
    case "final":
      return {
        content: [{ type: "text", text: event.content }],
      };
    case "error":
      return {
        content: [{ type: "text", text: `Error: ${event.message}` }],
      };
  }
}
