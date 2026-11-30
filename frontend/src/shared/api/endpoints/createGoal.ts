// src/shared/api/endpoints/createGoal.ts
import { POST } from "../client";

export type GoalDto = {
  deadline: string;
  name: string;
  targetKopecks: string;
};

export type GoalResponse = {
  createdAt: string;
  currentKopecks: string;
  deadline: string;
  id: string;
  name: string;
  recommendedMonthlyKopecks: string;
  targetKopecks: string;
  updatedAt: string;
};

export function createGoal(goalDto: GoalDto) {
  return POST<GoalResponse>("/v1/goals", goalDto);
}
