import { GET, PUT } from "../client";

export type BudgetItem = {
  categoryId: string;
  actualKopecks: string;
  incomeKopecks: string;
  limitKopecks: string | null;
  remainingKopecks: string | null;
  unplanned: boolean;
};

export type BudgetPlan = {
  mode: "fixed" | "percent";
  plannedIncomeKopecks: string;
  limits: { categoryId: string; limitKopecks: string }[];
};

export type Budget = {
  month: string;
  currency: string;
  actualKopecks: string;
  incomeKopecks: string;
  items: BudgetItem[];
  plan: BudgetPlan | null;
};

export function getBudget(month: string) {
  return GET<Budget>(`/v1/budgets/${month}`);
}

export function saveBudget(month: string, plan: BudgetPlan) {
  return PUT<Budget>(`/v1/budgets/${month}`, plan);
}
