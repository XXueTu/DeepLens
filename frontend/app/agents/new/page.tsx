"use client";

import { useState } from "react";
import { useRouter } from "next/navigation";
import { createAgent, type Agent } from "@/lib/api";

export default function NewAgentPage() {
  const router = useRouter();
  const [agent, setAgent] = useState<Agent>({
    name: "",
    description: "",
    system_prompt: "",
    llm: { provider: "openai", model: "gpt-4o", temperature: 0.7 },
    tools: [],
    datasets: [],
  });
  const [toolsInput, setToolsInput] = useState("");
  const [saving, setSaving] = useState(false);

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    setSaving(true);
    const payload = {
      ...agent,
      tools: toolsInput.split(",").map((t) => t.trim()).filter(Boolean),
    };
    const created = await createAgent(payload);
    setSaving(false);
    if (created) {
      router.push(`/agents/${created.id}`);
    }
  };

  return (
    <div className="max-w-3xl mx-auto p-6">
      <h1 className="text-2xl font-bold mb-6">Create Agent</h1>
      <form onSubmit={handleSubmit} className="space-y-4">
        <div>
          <label className="block text-sm font-medium mb-1">Name</label>
          <input
            className="w-full border rounded px-3 py-2"
            value={agent.name}
            onChange={(e) => setAgent({ ...agent, name: e.target.value })}
            required
          />
        </div>
        <div>
          <label className="block text-sm font-medium mb-1">Description</label>
          <input
            className="w-full border rounded px-3 py-2"
            value={agent.description}
            onChange={(e) => setAgent({ ...agent, description: e.target.value })}
          />
        </div>
        <div className="grid grid-cols-2 gap-4">
          <div>
            <label className="block text-sm font-medium mb-1">Provider</label>
            <select
              className="w-full border rounded px-3 py-2"
              value={agent.llm.provider}
              onChange={(e) => setAgent({ ...agent, llm: { ...agent.llm, provider: e.target.value } })}
            >
              <option>openai</option>
              <option>ark</option>
              <option>anthropic</option>
            </select>
          </div>
          <div>
            <label className="block text-sm font-medium mb-1">Model</label>
            <input
              className="w-full border rounded px-3 py-2"
              value={agent.llm.model}
              onChange={(e) => setAgent({ ...agent, llm: { ...agent.llm, model: e.target.value } })}
            />
          </div>
        </div>
        <div>
          <label className="block text-sm font-medium mb-1">Tools (comma separated)</label>
          <input
            className="w-full border rounded px-3 py-2"
            value={toolsInput}
            onChange={(e) => setToolsInput(e.target.value)}
            placeholder="web_search, calculator"
          />
        </div>
        <div>
          <label className="block text-sm font-medium mb-1">System Prompt</label>
          <textarea
            className="w-full border rounded px-3 py-2 h-40 font-mono text-sm"
            value={agent.system_prompt}
            onChange={(e) => setAgent({ ...agent, system_prompt: e.target.value })}
          />
        </div>
        <button
          type="submit"
          disabled={saving}
          className="px-4 py-2 bg-primary text-primary-foreground rounded-md disabled:opacity-50"
        >
          {saving ? "Creating..." : "Create Agent"}
        </button>
      </form>
    </div>
  );
}
