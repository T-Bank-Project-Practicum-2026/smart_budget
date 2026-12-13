import { POST } from "../client";

export type CreateOperationDTO = {
  amount: string;
  categoryId: string;
  ignored: boolean;
  mcc: string;
  merchant: string;
  occurredAt: string;
};

export type CreateOperationResponse = {
  amount: string;
  categoryId: string;
  createdAt: string;
  currency: string;
  externalId: string;
  id: string;
  ignored: boolean;
  importId: string;
  mcc: string;
  merchant: string;
  month: string;
  occurredAt: string;
  source: string;
};

export function createOperation(
  dto: CreateOperationDTO,
  idempotencyKey: string,
) {
  return POST<CreateOperationResponse>("/v1/operations", dto, undefined, {
    "Idempotency-Key": idempotencyKey,
  });
}
