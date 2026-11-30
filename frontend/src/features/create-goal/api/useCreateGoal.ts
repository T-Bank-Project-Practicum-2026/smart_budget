import { useMutation, useQueryClient } from "@tanstack/react-query";
import { login } from "../../../shared/api/endpoints/login";
import { QueryKeys } from "../../../shared/api/queryKeys";
import { queryClient } from "../../../shared/api";
import { createGoal, GoalDto } from "@/shared/api/endpoints/createGoal";

export function useCreateGoal() {
  return useMutation({
    mutationKey: [QueryKeys.createGoal],
    mutationFn: (goalDto: GoalDto) => createGoal(goalDto),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: [QueryKeys.goals] });
    },
  });
}
