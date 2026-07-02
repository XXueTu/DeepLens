"use client";

import { useState } from "react";
import { ChevronRight, ChevronDown, FileJson } from "lucide-react";
import { Collapsible, CollapsibleContent, CollapsibleTrigger } from "@/components/ui/collapsible";

export type ToolResultData = {
  id: string;
  output: unknown;
  duration_ms: number;
};

/**
 * Expandable panel showing the raw JSON output returned by a tool.
 */
export function ToolResultPanel({ result }: { result: ToolResultData }) {
  const [open, setOpen] = useState(false);
  return (
    <Collapsible open={open} onOpenChange={setOpen} className="border rounded-md p-2 my-1 bg-green-50/50">
      <CollapsibleTrigger className="flex items-center gap-2 text-sm w-full">
        {open ? <ChevronDown className="w-4 h-4" /> : <ChevronRight className="w-4 h-4" />}
        <FileJson className="w-4 h-4" />
        <span className="font-medium">工具返回</span>
        <span className="text-xs text-muted-foreground ml-auto">{result.duration_ms}ms</span>
      </CollapsibleTrigger>
      <CollapsibleContent>
        <pre className="text-xs bg-muted p-2 rounded mt-2 overflow-auto max-h-80">
          {JSON.stringify(result.output, null, 2)}
        </pre>
      </CollapsibleContent>
    </Collapsible>
  );
}
