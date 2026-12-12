import React from "react";
import styles from "./ExpensesBody.module.scss";
import { formatCurrency } from "../../lib/format-currency";
import { CategoryBadge } from "../../../entities/category";
import { Operation } from "@/shared/api/endpoints/getOperations";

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
  return (
    <div className={styles.container}>
      <div className={styles.info}>
        <div className={styles.logo}>
          <img src="https://krasnoeibeloe.servicecdn.ru/upload/resize_cache/iblock/14c/hxyzlkso2vi7qz709wvyrogckwpmhhth/1200_800_1/Red_icon.jpg" />
        </div>
        <div className={styles.content}>
          <span>{merchant}</span>
          <CategoryBadge categoryId={categoryId} title={mcc} color="#33ff00" />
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
