"use client";

import { useEffect, useState } from "react";
import { useRouter, useParams } from "next/navigation";
import { getAgent, updateAgent, type Agent } from "@/lib/api";

export default function EditAgentPage() {
  const router = useRouter();
  const params = useParams();
  const id = params.id as string;

  const [agent, setAgent] = useState<Agent | null>(null);
  const [toolsInput, setToolsInput] = useState("");
  const [saving, setSaving] = useState(false);

  useEffect(() => {
    getAgent(id).then((data) => {
      setAgent(data);
      setToolsInput((data.tools || []).join(", "));
    });
  }, [id]);

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!agent) return;
    setSaving(true);
    const payload = {
      ...agent,
      tools: toolsInput.split(",").map((t) => t.trim()).filter(Boolean),
    };
    await updateAgent(id, payload);
    setSaving(false);
    router.push("/agents");
  };

  if (!agent) {
    return <div className="p-6">Loading...</div>;
  }

  return (
    <div className="max-w-3xl mx-auto p-6">
      <h1 className="text-2xl font-bold mb-6">Edit Agent</h1>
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
              value={agent.llm?.provider || "openai"}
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
              value={agent.llm?.model || ""}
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
            value={agent.system_prompt || ""}
            onChange={(e) => setAgent({ ...agent, system_prompt: e.target.value })}
          />
        </div>
        <button
          type="submit"
          disabled={saving}
          className="px-4 py-2 bg-primary text-primary-foreground rounded-md disabled:opacity-50"
        >
          {saving ? "Saving..." : "Save Changes"}
        </button>
      </form>
    </div>
  );
}
