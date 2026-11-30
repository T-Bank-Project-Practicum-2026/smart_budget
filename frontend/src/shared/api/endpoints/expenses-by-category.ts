import { GET } from "../client";

export type Currency = "RUB" | "USD" | "EUR";
export type Expense = {
  amount: string;
  categoryId: string;
};

export type ExpensesByCategory = {
  currency: Currency;
  items: Expense[];
  month: string;
  total: string;
};

export function expensesByCategory(month: string) {
  return GET<ExpensesByCategory>(`/v1/expenses/by-category?month=${month}`);
}
