import React, { useState } from "react";
import styles from "./ExpensesBody.module.scss";
import { formatCurrency } from "../../lib/format-currency";
import { CategoryBadge } from "../../../entities/category";
import { Operation } from "@/shared/api/endpoints/getOperations";
import {
  CATEGORIES_BY_NAME,
  getCategoryIconUrl,
} from "@/features/operations/config/categories";
import { ChangeOperationCategoryModal } from "@/features/operations/ui/ChangeOperationCategoryModal/ChangeOperationCategoryModal";

export type ExpensesBodyProps = {
  amount: string;
  mcc: string;
  merchant: string;
};

export default function ExpensesBody({
  categoryId,
  id,
  amount,
  occurredAt,
  merchant,
}: Operation) {
  const [isCategoryModalOpen, setIsCategoryModalOpen] = useState(false);

  type CategoryKey = keyof typeof CATEGORIES_BY_NAME;

  const DEFAULT_CATEGORY = { name: "Неизвестно", color: "#484848" } as const;

  const categoryData =
    categoryId && categoryId in CATEGORIES_BY_NAME
      ? CATEGORIES_BY_NAME[categoryId as CategoryKey]
      : DEFAULT_CATEGORY;

  return (
    <>
      <div className={styles.container}>
        <div className={styles.info}>
          <div
            className={styles.logo}
            style={{
              background: `linear-gradient(to right, ${categoryData.color}, ${categoryData.color}80)`,
              outline: `2px solid ${categoryData.color}`,
            }}
          >
            <img src={getCategoryIconUrl(categoryId)} alt="" />
          </div>
          <div className={styles.content}>
            <span>{merchant}</span>
            <div
              onClick={() => setIsCategoryModalOpen(true)}
              role="button"
              tabIndex={0}
              className={styles.categoryButton}
              onKeyDown={(e) => {
                if (e.key === "Enter" || e.key === " ") {
                  e.preventDefault();
                  setIsCategoryModalOpen(true);
                }
              }}
            >
              <CategoryBadge
                title={categoryData.name}
                color={categoryData.color}
                image={getCategoryIconUrl(categoryId)}
              />
              <span className={styles.editHint} aria-hidden="true">
                <svg
                  width="13"
                  height="13"
                  viewBox="0 0 24 24"
                  fill="none"
                  stroke="currentColor"
                  strokeWidth="2"
                  strokeLinecap="round"
                  strokeLinejoin="round"
                >
                  <path d="M17 3a2.85 2.83 0 1 1 4 4L7.5 20.5 2 22l1.5-5.5Z" />
                  <path d="m15 5 4 4" />
                </svg>
              </span>
            </div>
          </div>
        </div>

        <div className={styles.date_content}>
          <span>{formatCurrency(Number(amount) / 100)}</span>
          <span className={styles.date}>
            {new Date(occurredAt).toLocaleTimeString()}
          </span>
        </div>
      </div>
      <ChangeOperationCategoryModal
        isOpen={isCategoryModalOpen}
        onClose={() => setIsCategoryModalOpen(false)}
        operationId={id}
        merchant={merchant}
        currentCategoryId={categoryId}
      />
    </>
  );
}
