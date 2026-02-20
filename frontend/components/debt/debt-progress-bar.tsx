import { Progress } from "@/components/ui/progress";
import { formatPercent } from "@/lib/utils";

interface DebtProgressBarProps {
  progressPercent: number;
}

export function DebtProgressBar({ progressPercent }: DebtProgressBarProps) {
  const clamped = Math.max(0, Math.min(100, progressPercent));
  return (
    <div className="space-y-1">
      <div className="flex justify-between text-xs text-muted-foreground">
        <span>Paid off</span>
        <span>{formatPercent(clamped)}</span>
      </div>
      <Progress value={clamped} className="h-2" />
    </div>
  );
}
