import { GET } from "../client";

export type Operation = {
  categoryId: string | null;
  id: string;
  externalId: string;
  occurredAt: string; // ISO
  month: string; // "2026-10"
  amount: string; // "-17999" — в копейках, со знаком
  currency: "RUB" | "USD" | "EUR";
  merchant: string;
  mcc: string;
  importId: string;
  createdAt: string;
};

export function getOperations() {
  return GET<Operation[]>("/v1/operations");
}
