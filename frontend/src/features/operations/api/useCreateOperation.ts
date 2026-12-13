import { useMutation } from "@tanstack/react-query";
import { QueryKeys, queryClient } from "@/shared/api";
import {
  createOperation,
  type CreateOperationDTO,
} from "@/shared/api/endpoints/createOperation";

type CreateOperationArgs = {
  dto: CreateOperationDTO;
  idempotencyKey: string;
};

export function useCreateOperation() {
  return useMutation({
    mutationKey: [QueryKeys.createOperation],
    mutationFn: ({ dto, idempotencyKey }: CreateOperationArgs) =>
      createOperation(dto, idempotencyKey),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: [QueryKeys.operations] });
      queryClient.invalidateQueries({ queryKey: [QueryKeys.expenses] });
    },
  });
}
