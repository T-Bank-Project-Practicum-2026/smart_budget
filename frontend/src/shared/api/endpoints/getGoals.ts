import { GET } from "../client";

export type Goal = {
  createdAt: string;
  currentKopecks: string;
  deadline: Date;
  id: string;
  name: string;
  recommendedMonthlyKopecks: string;
  targetKopecks: string;
  updatedAt: Date;
};

export function getGoals() {
  return GET<Goal[]>("/v1/goals");
}
