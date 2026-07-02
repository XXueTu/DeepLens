"use client";

import { useState } from "react";
import { ChevronRight, ChevronDown, Wrench } from "lucide-react";
import { Collapsible, CollapsibleContent, CollapsibleTrigger } from "@/components/ui/collapsible";

export type ToolCallData = {
  id: string;
  name: string;
  input: unknown;
};

/**
 * Collapsible card showing the tool name and its input arguments.
 */
export function ToolCallCard({ toolCall }: { toolCall: ToolCallData }) {
  const [open, setOpen] = useState(false);
  return (
    <Collapsible open={open} onOpenChange={setOpen} className="border rounded-md p-2 my-1 bg-muted/30">
      <CollapsibleTrigger className="flex items-center gap-2 text-sm w-full">
        {open ? <ChevronDown className="w-4 h-4" /> : <ChevronRight className="w-4 h-4" />}
        <Wrench className="w-4 h-4" />
        <span className="font-medium">调用工具</span>
        <code className="ml-1 text-xs bg-muted px-1 rounded">{toolCall.name}</code>
      </CollapsibleTrigger>
      <CollapsibleContent>
        <pre className="text-xs bg-muted p-2 rounded mt-2 overflow-auto max-h-60">
          {JSON.stringify(toolCall.input, null, 2)}
        </pre>
      </CollapsibleContent>
    </Collapsible>
  );
}
