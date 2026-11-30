import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { login } from "../../../shared/api/endpoints/login";
import { QueryKeys } from "../../../shared/api/queryKeys";
import { queryClient } from "../../../shared/api";
import { getGoals } from "@/shared/api/endpoints/getGoals";

export function useGoals() {
  return useQuery({
    queryKey: [QueryKeys.goals],
    queryFn: getGoals,
  });
}
