import { useMutation, useQueryClient } from "@tanstack/react-query";
import { login } from "../../../shared/api/endpoints/login";
import { QueryKeys } from "../../../shared/api/queryKeys";
import { queryClient } from "../../../shared/api";

export function useCreateGoal() {
  return useMutation({
    mutationKey: [QueryKeys.createGoal],
    mutationFn: login,
    onSuccess: (user) => queryClient.setQueryData([QueryKeys.me], user),
  });
}
