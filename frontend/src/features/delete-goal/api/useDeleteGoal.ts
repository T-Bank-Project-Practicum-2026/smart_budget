import { useMutation } from "@tanstack/react-query";
import { QueryKeys } from "../../../shared/api/queryKeys";
import { queryClient } from "../../../shared/api";
import { deleteGoal } from "@/shared/api/endpoints/deleteGoal";

export function useDeleteGoal() {
  return useMutation({
    mutationKey: [QueryKeys.deleteGoal],
    mutationFn: (id: string) => deleteGoal(id),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: [QueryKeys.goals] });
    },
  });
}
