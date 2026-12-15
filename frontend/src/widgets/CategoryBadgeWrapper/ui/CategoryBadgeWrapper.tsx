import React from "react";
import styles from "./CategoryBadgeWrapper.module.scss";
import {
  CategoryBadge,
  CategoryBadgeSkeleton,
} from "../../../entities/category";
import { useBudget } from "@/widgets/radial-chart/api/useBudget";
import {
  getCategory,
  getCategoryIconUrl,
} from "@/features/operations/config/categories";

export type CategoryFlowType = "expense" | "income";

export type CategoryBadgeWrapperProps = {
  month: string;
  flowType: CategoryFlowType;
  selectedCategories: string[];
  onToggleCategory: (categoryId: string) => void;
};

export function CategoryBadgeWrapper({
  month,
  flowType,
  selectedCategories,
  onToggleCategory,
}: CategoryBadgeWrapperProps) {
  const budget = useBudget(month);

  if (budget.isPending) {
    return (
      <div className={styles.container}>
        {[0, 1, 2, 3, 4].map((i) => (
          <CategoryBadgeSkeleton key={i} />
        ))}
      </div>
    );
  }

  const items = (budget.data?.items ?? [])
    .map((item) => {
      const id = item.categoryId ?? "uncategorized";
      const raw =
        flowType === "income" ? item.incomeKopecks : item.actualKopecks;
      return {
        id,
        categoryId: item.categoryId,
        amount: Number(raw) || 0,
      };
    })
    .filter((item) => item.amount > 0)
    .sort((a, b) => b.amount - a.amount);

  if (items.length === 0) {
    return (
      <p className={styles.empty}>
        {flowType === "income"
          ? "Доходов по категориям за этот месяц нет"
          : "Расходов по категориям за этот месяц нет"}
      </p>
    );
  }

  const hasSelection = selectedCategories.length > 0;

  return (
    <div className={styles.container}>
      {items.map((item) => {
        const isSelected = selectedCategories.includes(item.id);
        const cat = getCategory(item.categoryId);

        return (
          <button
            key={item.id}
            type="button"
            onClick={() => onToggleCategory(item.id)}
            aria-pressed={isSelected}
            className={`${styles.pillButton} ${isSelected ? styles.pillSelected : ""} ${
              hasSelection && !isSelected ? styles.pillDimmed : ""
            }`}
          >
            <CategoryBadge
              color={cat.color}
              title={cat.name}
              value={item.amount / 100}
              image={getCategoryIconUrl(item.categoryId)}
            />
          </button>
        );
      })}
    </div>
  );
}
