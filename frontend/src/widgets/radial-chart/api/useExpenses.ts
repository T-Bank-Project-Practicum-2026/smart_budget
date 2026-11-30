import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { login } from "../../../shared/api/endpoints/login";
import { QueryKeys } from "../../../shared/api/queryKeys";
import { queryClient } from "../../../shared/api";
import { createGoal, GoalDto } from "@/shared/api/endpoints/createGoal";
import { expensesByCategory } from "@/shared/api/endpoints/expenses-by-category";

export function useExpenses(month: string) {
  return useQuery({
    queryKey: [QueryKeys.expenses, month],
    queryFn: () => expensesByCategory(month),
  });
}
