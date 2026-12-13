import { useQuery } from "@tanstack/react-query";
import { getBudget } from "@/shared/api/endpoints/getBudget";
import { QueryKeys } from "@/shared/api/queryKeys";

export function useBudget(month: string) {
  return useQuery({
    queryKey: [QueryKeys.expenses, "budget", month],
    queryFn: () => getBudget(month),
  });
}
