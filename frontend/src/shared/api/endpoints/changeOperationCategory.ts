import { PATCH } from "../client";
import type { Operation } from "./getOperations";

export type ChangeOperationCategoryDto = {
  id: string;
  categoryId: string | null;
};

export function changeOperationCategory({
  id,
  categoryId,
}: ChangeOperationCategoryDto) {
  return PATCH<Operation>(`/v1/operations/${id}/category`, { categoryId });
}
