import { GET } from "../client";

export type GoalDto = {
  deadline: Date;
  name: string;
  targetKopecks: string;
};

export type Goal = {};

export function createGoal(goalDto: GoalDto) {
  return GET<GoalDto>("/v1/goals");
}
