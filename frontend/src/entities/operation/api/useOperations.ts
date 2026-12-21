import { useQuery } from "@tanstack/react-query";
import { QueryKeys } from "../../../shared/api/queryKeys";
import { getOperations } from "@/shared/api/endpoints/getOperations";

export function useOperations(month?: string) {
  return useQuery({
    queryKey: month ? [QueryKeys.operations, month] : [QueryKeys.operations],
    queryFn: () => getOperations(month),
  });
}
