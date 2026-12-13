import React from "react";
import styles from "./ExpensesBody.module.scss";
import { formatCurrency } from "../../lib/format-currency";
import { CategoryBadge } from "../../../entities/category";
import { Operation } from "@/shared/api/endpoints/getOperations";
import {
  CATEGORIES_BY_NAME,
  getCategoryIconUrl,
} from "@/features/operations/config/categories";
import Wallet from "@shared/ui/logo/wallet.svg";

export type ExpensesBodyProps = {
  amount: string;
  mcc: string;
  merchant: string;
};

export default function ExpensesBody({
  categoryId,
  id,
  externalId,
  occurredAt,
  month,
  amount,
  currency,
  merchant,
  mcc,
  importId,
  createdAt,
}: Operation) {
  type CategoryKey = keyof typeof CATEGORIES_BY_NAME;

  const DEFAULT_CATEGORY = { name: "Неизвестно", color: "#484848" } as const;

  const categoryData =
    categoryId in CATEGORIES_BY_NAME
      ? CATEGORIES_BY_NAME[categoryId as CategoryKey]
      : DEFAULT_CATEGORY;

  return (
    <div className={styles.container}>
      <div className={styles.info}>
        <div
          className={styles.logo}
          style={{
            background: `linear-gradient(to right, ${categoryData.color}, ${categoryData.color}80)`,
            outline: `2px solid ${categoryData.color}`,
          }}
        >
          <img src={getCategoryIconUrl(categoryId)} />
        </div>
        <div className={styles.content}>
          <span>{merchant}</span>
          <CategoryBadge
            title={categoryData.name}
            color={categoryData.color}
            image={getCategoryIconUrl(categoryId)}
          />
        </div>
      </div>

      <div className={styles.date_content}>
        <span>{formatCurrency(Number(amount) / 100)}</span>
        <span className={styles.date}>
          {new Date(occurredAt).toLocaleTimeString()}
        </span>
      </div>
    </div>
  );
}
