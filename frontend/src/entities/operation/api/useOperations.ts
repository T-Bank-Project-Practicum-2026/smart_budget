import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { login } from "../../../shared/api/endpoints/login";
import { QueryKeys } from "../../../shared/api/queryKeys";
import { queryClient } from "../../../shared/api";
import { getGoals } from "@/shared/api/endpoints/getGoals";
import { getOperations } from "@/shared/api/endpoints/getOperations";

export function useOperations() {
  return useQuery({
    queryKey: [QueryKeys.operations],
    queryFn: getOperations,
  });
}
