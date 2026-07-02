"use client";

import * as React from "react";

interface CollapsibleContextValue {
  open: boolean;
  onOpenChange: (open: boolean) => void;
}

const CollapsibleContext = React.createContext<CollapsibleContextValue | null>(null);

function useCollapsible() {
  const ctx = React.useContext(CollapsibleContext);
  if (!ctx) throw new Error("Collapsible components must be used inside <Collapsible />");
  return ctx;
}

interface CollapsibleProps {
  open: boolean;
  onOpenChange?: (open: boolean) => void;
  children: React.ReactNode;
  className?: string;
}

/**
 * Minimal collapsible primitive used by ToolCallCard and ToolResultPanel.
 * Replace with Radix UI Collapsible (via shadcn/ui) once the project is migrated to Next.js.
 */
export function Collapsible({ open, onOpenChange, children, className }: CollapsibleProps) {
  const value = React.useMemo(
    () => ({ open, onOpenChange: onOpenChange ?? (() => {}) }),
    [open, onOpenChange]
  );
  return (
    <CollapsibleContext.Provider value={value}>
      <div className={className} data-state={open ? "open" : "closed"}>
        {children}
      </div>
    </CollapsibleContext.Provider>
  );
}

export function CollapsibleTrigger({
  children,
  className,
}: {
  children: React.ReactNode;
  className?: string;
}) {
  const { open, onOpenChange } = useCollapsible();
  return (
    <button
      type="button"
      onClick={() => onOpenChange(!open)}
      className={`cursor-pointer ${className ?? ""}`}
    >
      {children}
    </button>
  );
}

export function CollapsibleContent({
  children,
  className,
}: {
  children: React.ReactNode;
  className?: string;
}) {
  const { open } = useCollapsible();
  if (!open) return null;
  return <div className={className}>{children}</div>;
}
