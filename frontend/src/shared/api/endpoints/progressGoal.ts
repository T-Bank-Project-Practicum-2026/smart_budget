import { PATCH } from "../client";
import { Goal } from "./getGoals";

export type ProgressGoalDto = {
  id: string;
  amountKopecks: string;
  idempotencyKey: string;
};

export function progressGoal({
  id,
  amountKopecks,
  idempotencyKey,
}: ProgressGoalDto) {
  return PATCH<Goal>(`/v1/goals/${id}/progress`, { amountKopecks }, undefined, {
    "Idempotency-Key": idempotencyKey,
  });
}
