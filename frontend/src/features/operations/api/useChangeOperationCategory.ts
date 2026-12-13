import { useMutation } from "@tanstack/react-query";
import { QueryKeys } from "@/shared/api/queryKeys";
import { queryClient } from "@/shared/api";
import {
  changeOperationCategory,
  type ChangeOperationCategoryDto,
} from "@/shared/api/endpoints/changeOperationCategory";

export function useChangeOperationCategory() {
  return useMutation({
    mutationKey: [QueryKeys.changeOperationCategory],
    mutationFn: (dto: ChangeOperationCategoryDto) =>
      changeOperationCategory(dto),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: [QueryKeys.operations] });
      queryClient.invalidateQueries({ queryKey: [QueryKeys.expenses] });
    },
  });
}
