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

export function getOperations(month?: string) {
  const params = new URLSearchParams();
  if (month) params.set("month", month);
  params.set("limit", "100");
  const qs = params.toString();
  return GET<Operation[]>(`/v1/operations${qs ? `?${qs}` : ""}`);
}
