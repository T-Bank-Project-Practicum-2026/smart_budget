import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { login } from "../../../shared/api/endpoints/login";
import { QueryKeys } from "../../../shared/api/queryKeys";
import { queryClient } from "../../../shared/api";
import { getGoals } from "@/shared/api/endpoints/getGoals";
import { progressGoal } from "@/shared/api/endpoints/progressGoal";

export function useProgressGoal() {
  return useMutation({
    mutationKey: [QueryKeys.progressGoal],
    mutationFn: progressGoal,
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: [QueryKeys.goals] });
    },
  });
}
