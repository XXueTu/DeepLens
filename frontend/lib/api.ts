const API_BASE = "/api/v1";

export type Agent = {
  id?: string;
  name: string;
  description?: string;
  system_prompt?: string;
  llm: {
    provider: string;
    model: string;
    temperature?: number;
    max_tokens?: number;
  };
  tools: string[];
  datasets: string[];
};

export async function listAgents(): Promise<Agent[]> {
  const res = await fetch(`${API_BASE}/agents`);
  const data = await res.json();
  return data.agents || [];
}

export async function getAgent(id: string): Promise<Agent> {
  const res = await fetch(`${API_BASE}/agents/${id}`);
  return res.json();
}

export async function createAgent(agent: Agent): Promise<Agent> {
  const res = await fetch(`${API_BASE}/agents`, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(agent),
  });
  return res.json();
}

export async function updateAgent(id: string, agent: Agent): Promise<Agent> {
  const res = await fetch(`${API_BASE}/agents/${id}`, {
    method: "PUT",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(agent),
  });
  return res.json();
}

export async function deleteAgent(id: string): Promise<void> {
  await fetch(`${API_BASE}/agents/${id}`, { method: "DELETE" });
}
