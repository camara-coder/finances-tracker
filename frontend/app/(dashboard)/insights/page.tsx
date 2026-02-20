"use client";

import { useState } from "react";
import { useQuery, useMutation, useQueryClient } from "@tanstack/react-query";
import { DashboardShell } from "@/components/layout/dashboard-shell";
import { Card, CardContent, CardFooter, CardHeader, CardTitle } from "@/components/ui/card";
import { Button } from "@/components/ui/button";
import { Badge } from "@/components/ui/badge";
import { Skeleton } from "@/components/ui/skeleton";
import { insightsApi } from "@/lib/api";
import { formatDate } from "@/lib/utils";
import type { Insight } from "@/lib/types";
import { ThumbsUp, ThumbsDown, Sparkles } from "lucide-react";

const insightTypeLabels: Record<string, string> = {
  progress_summary: "Progress Summary",
  payment_optimization: "Payment Tip",
  spending_pattern: "Spending Pattern",
  anomaly_explanation: "Anomaly Detected",
  celebration: "Milestone",
};

const insightTypeColors: Record<string, "default" | "secondary" | "success" | "warning"> = {
  progress_summary: "default",
  payment_optimization: "success",
  spending_pattern: "warning",
  anomaly_explanation: "secondary",
  celebration: "success",
};

function InsightCard({ insight }: { insight: Insight }) {
  const queryClient = useQueryClient();
  const [userFeedback, setUserFeedback] = useState<"helpful" | "not_helpful" | null>(null);

  const feedbackMutation = useMutation({
    mutationFn: (feedback: "helpful" | "not_helpful") =>
      insightsApi.addFeedback(insight.id, feedback),
    onSuccess: (_, feedback) => {
      setUserFeedback(feedback);
      queryClient.invalidateQueries({ queryKey: ["insights"] });
    },
  });

  return (
    <Card>
      <CardHeader className="pb-2">
        <div className="flex items-start justify-between gap-2">
          <div className="flex items-center gap-2">
            <Sparkles className="h-4 w-4 text-primary" />
            <Badge variant={insightTypeColors[insight.insight_type] ?? "default"}>
              {insightTypeLabels[insight.insight_type] ?? insight.insight_type}
            </Badge>
          </div>
          <span className="text-xs text-muted-foreground shrink-0">
            {formatDate(insight.created_at)}
          </span>
        </div>
      </CardHeader>
      <CardContent>
        <p className="text-sm leading-relaxed whitespace-pre-line">{insight.content}</p>
      </CardContent>
      <CardFooter className="justify-between pt-0">
        <span className="text-xs text-muted-foreground">Was this helpful?</span>
        <div className="flex items-center gap-2">
          <Button
            variant={userFeedback === "helpful" ? "default" : "ghost"}
            size="sm"
            className="h-7 px-2"
            onClick={() => feedbackMutation.mutate("helpful")}
            disabled={userFeedback !== null || feedbackMutation.isPending}
          >
            <ThumbsUp className="h-3 w-3 mr-1" />
            <span className="text-xs">{insight.helpful_votes + (userFeedback === "helpful" ? 1 : 0)}</span>
          </Button>
          <Button
            variant={userFeedback === "not_helpful" ? "destructive" : "ghost"}
            size="sm"
            className="h-7 px-2"
            onClick={() => feedbackMutation.mutate("not_helpful")}
            disabled={userFeedback !== null || feedbackMutation.isPending}
          >
            <ThumbsDown className="h-3 w-3 mr-1" />
            <span className="text-xs">{insight.not_helpful_votes + (userFeedback === "not_helpful" ? 1 : 0)}</span>
          </Button>
        </div>
      </CardFooter>
    </Card>
  );
}

export default function InsightsPage() {
  const { data: insights, isLoading } = useQuery({
    queryKey: ["insights"],
    queryFn: () => insightsApi.list(),
    staleTime: 5 * 60 * 1000,
  });

  return (
    <DashboardShell>
      <div className="space-y-4">
        <div>
          <h2 className="text-2xl font-bold">AI Insights</h2>
          <p className="text-muted-foreground text-sm">
            Personalized tips and analysis powered by local AI (Ollama)
          </p>
        </div>

        {isLoading ? (
          <div className="grid gap-4 md:grid-cols-2">
            {Array.from({ length: 4 }).map((_, i) => (
              <Card key={i}>
                <CardHeader className="pb-2">
                  <Skeleton className="h-5 w-32" />
                </CardHeader>
                <CardContent>
                  <Skeleton className="h-4 w-full mb-2" />
                  <Skeleton className="h-4 w-3/4" />
                </CardContent>
              </Card>
            ))}
          </div>
        ) : !insights?.length ? (
          <Card>
            <CardContent className="py-12 text-center">
              <Sparkles className="h-10 w-10 mx-auto text-muted-foreground mb-3" />
              <p className="text-muted-foreground">No insights yet.</p>
              <p className="text-sm text-muted-foreground mt-1">
                Run the worker to generate your first AI-powered insights.
              </p>
            </CardContent>
          </Card>
        ) : (
          <div className="grid gap-4 md:grid-cols-2">
            {insights.map((insight) => (
              <InsightCard key={insight.id} insight={insight} />
            ))}
          </div>
        )}
      </div>
    </DashboardShell>
  );
}
