import { DELETE } from "../client";

export function deleteGoal(id: string) {
  return DELETE<void>(`/v1/goals/${id}`);
}
