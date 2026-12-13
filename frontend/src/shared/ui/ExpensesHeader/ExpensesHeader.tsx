import React from "react";
import styles from "./ExpensesHeader.module.scss";
import { formatCurrency } from "../../lib/format-currency";
import { CategoryBadge } from "../../../entities/category";
import image from "./chevron-down.svg";
import { Operation } from "@/shared/api/endpoints/getOperations";
import {
  getCategory,
  getCategoryIconUrl,
} from "@/features/operations/config/categories";

export type ExpensesHeaderProps = {
  date: string;
  total: number;
  items: Operation[];
  isOpen?: boolean;
};

const SHOW_CATEGORIES = 3;

export default function ExpensesHeader({
  date,
  total,
  items,
  isOpen = true,
}: ExpensesHeaderProps) {
  const allCategoryIds = [...new Set(items.map((item) => item.categoryId))];
  const visibleCategoryIds = allCategoryIds.slice(0, SHOW_CATEGORIES);
  const hiddenCount = allCategoryIds.length - SHOW_CATEGORIES;

  return (
    <div className={styles.container}>
      <div className={styles.title}>
        <div>
          <img
            src={image}
            style={{
              transform: isOpen ? undefined : "rotate(-90deg)",
              transition: "transform 300ms",
            }}
          />
        </div>
        <h2>{date}</h2>
        <div className={styles.categories}>
          <div className={styles.categories}>
            {visibleCategoryIds.map((categoryId) => (
              <CategoryBadge
                key={categoryId}
                className={styles.category}
                color={getCategory(categoryId).color}
                image={getCategoryIconUrl(categoryId)}
              />
            ))}
            {hiddenCount > 0 && <span>+{hiddenCount}</span>}
          </div>
        </div>
      </div>
      <a>
        {total > 0
          ? `+ ${formatCurrency(total)}`
          : total < 0
            ? `- ${formatCurrency(Math.abs(total))}`
            : formatCurrency(0)}
      </a>
    </div>
  );
}
