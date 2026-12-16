import type * as React from "react";
import {
  Popover,
  PopoverContent,
  PopoverDescription,
  PopoverTitle,
  PopoverTrigger,
} from "@/components/ui/popover";
import { Tooltip, TooltipContent, TooltipTrigger } from "@/components/ui/tooltip";

/**
 * Explains a link or a part of one on hover. Touch screens never show it, so
 * the text must also be reachable elsewhere; outside links use ExplainPopover.
 */
export function HoverHint({ content, trigger }: { content: React.ReactNode; trigger: React.ReactElement }) {
  if (!content) return trigger;
  return (
    <Tooltip>
      <TooltipTrigger render={trigger} />
      <TooltipContent side="bottom">{content}</TooltipContent>
    </Tooltip>
  );
}

/** Explains its children on hover, tap and keyboard. */
export function ExplainPopover({
  title,
  text,
  children,
}: {
  title: string;
  text: string | undefined;
  children: React.ReactNode;
}) {
  if (!text) return children;
  return (
    <Popover>
      <PopoverTrigger openOnHover className="cursor-help rounded-md text-left">
        {children}
      </PopoverTrigger>
      <PopoverContent>
        <PopoverTitle>{title}</PopoverTitle>
        <PopoverDescription>{text}</PopoverDescription>
      </PopoverContent>
    </Popover>
  );
}
