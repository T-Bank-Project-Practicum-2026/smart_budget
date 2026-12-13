import React from "react";
import styles from "./CategoryBadgeWrapper.module.scss";
import {
  CategoryBadge,
  CategoryBadgeSkeleton,
} from "../../../entities/category";
import { AddCategoryBadge } from "../../../features/addCategory/ui/AddCategoryBadge";
import { useExpenses } from "@/widgets/radial-chart/api/useExpenses";
import {
  CATEGORIES_BY_NAME,
  getCategory,
  getCategoryIconUrl,
} from "@/features/operations/config/categories";

export type CategoryBadgeWrapperProps = {
  month: string;
};

export function CategoryBadgeWrapper({ month }: CategoryBadgeWrapperProps) {
  const expensesByCategory = useExpenses(month);

  if (expensesByCategory.isPending) {
    return (
      <div className={styles.container}>
        {[0, 1, 2, 3, 4].map((i) => (
          <CategoryBadgeSkeleton key={i} />
        ))}
      </div>
    );
  }

  return (
    <div className={styles.container}>
      {expensesByCategory.data?.items.map((item) => (
        <CategoryBadge
          key={item.categoryId}
          color={getCategory(item.categoryId).color}
          title={getCategory(item.categoryId).name}
          value={Number(item.amount) / 100}
          image={getCategoryIconUrl(item.categoryId)}
        />
      ))}
    </div>
  );
}
