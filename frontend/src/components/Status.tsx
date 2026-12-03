import { LoaderCircle } from "lucide-react";
import { cn } from "@/lib/utils";

/** A spinner with a line saying what is loading. */
export function Loading({ children, className }: { children: React.ReactNode; className?: string }) {
  return (
    <p role="status" className={cn("flex items-center gap-2 text-haze", className)}>
      <LoaderCircle className="size-4 animate-spin" aria-hidden />
      {children}
    </p>
  );
}

/** A line explaining something went wrong. */
export function ErrorText({ children, className }: { children: React.ReactNode; className?: string }) {
  return (
    <p role="alert" className={cn("text-destructive", className)}>
      {children}
    </p>
  );
}
