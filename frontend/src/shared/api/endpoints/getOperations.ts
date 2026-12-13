import { GET } from "../client";

export type Operation = {
  categoryId: string;
  id: string;
  externalId: string;
  occurredAt: string;
  month: string;
  amount: string;
  currency: "RUB" | "USD" | "EUR";
  merchant: string;
  mcc: string;
  importId: string;
  createdAt: string;
};

export function getOperations() {
  return GET<Operation[]>("/v1/operations");
}
