import { useState } from "react";
import { OperationsSkeleton } from "@/entities/operation/ui/OperationsSkeleton";
import styles from "./OperationsList.module.scss";
import { useOperations } from "@/entities/operation/api/useOperations";
import { groupOperationsByDay } from "@/shared/lib/group-operations";
import OperationsGroup from "@/entities/operation/ui/OperationsGroup";
import {
  OperationsSortSelect,
  OperationsSortValue,
} from "./OperationsSortSelect";
import { MONTH_NAMES } from "@/pages/budget/ui/BudgetPage";

type OperationTypeFilter = "all" | "expense" | "income";

export type OperationsListProps = {
  month: string;
  selectedCategories?: string[];
  onClearCategories?: () => void;
};

export function OperationsList({
  month,
  selectedCategories = [],
  onClearCategories,
}: OperationsListProps) {
  const operations = useOperations(month);
  const [sortBy, setSortBy] = useState<OperationsSortValue>("date_desc");
  const [typeFilter, setTypeFilter] = useState<OperationTypeFilter>("all");

  if (operations.isPending) {
    return <OperationsSkeleton />;
  }

  if (operations.isError) {
    return <div>Не удалось загрузить операции</div>;
  }

  const monthOperations = (operations.data ?? []).filter(
    (o) => (o.month ?? o.occurredAt).slice(0, 7) === month.slice(0, 7),
  );

  if (monthOperations.length === 0) {
    return <div>Операций за этот месяц нет</div>;
  }

  let filtered =
    selectedCategories.length > 0
      ? monthOperations.filter((o) =>
          selectedCategories.includes(o.categoryId ?? "uncategorized"),
        )
      : monthOperations;

  if (typeFilter === "expense") {
    filtered = filtered.filter((o) => Number(o.amount) < 0);
  } else if (typeFilter === "income") {
    filtered = filtered.filter((o) => Number(o.amount) > 0);
  }

  const sorted = [...filtered].sort((a, b) => {
    switch (sortBy) {
      case "date_asc":
        return (
          new Date(a.occurredAt).getTime() - new Date(b.occurredAt).getTime()
        );
      case "amount_desc":
        return Number(b.amount) - Number(a.amount);
      case "amount_asc":
        return Number(a.amount) - Number(b.amount);
      case "date_desc":
      default:
        return (
          new Date(b.occurredAt).getTime() - new Date(a.occurredAt).getTime()
        );
    }
  });

  const isAmountSort = sortBy === "amount_desc" || sortBy === "amount_asc";

  const amountTitlePrefix =
    typeFilter === "expense"
      ? "Расходы"
      : typeFilter === "income"
        ? "Доходы"
        : "Все операции";

  const groups = isAmountSort
    ? sorted.length > 0
      ? [
          {
            dateKey: `${typeFilter}-${sortBy}`,
            title: `${amountTitlePrefix} (${sortBy === "amount_desc" ? "по убыванию" : "по возрастанию"})`,
            items: sorted,
            total:
              sorted.reduce((acc, item) => acc + Number(item.amount), 0) / 100,
          },
        ]
      : []
    : sortBy === "date_asc"
      ? [...groupOperationsByDay(sorted)].reverse()
      : groupOperationsByDay(sorted);

  return (
    <div className={styles.list}>
      <div className={styles.toolbar}>
        <div className={styles.filterBar}>
          <h2 className={styles.heading}>
            Операции в {MONTH_NAMES[Number(month.split("-")[1]) - 1].declension}
          </h2>
          {selectedCategories.length > 0 && (
            <>
              <span>· выбрано: {selectedCategories.length}</span>
              {onClearCategories && (
                <button
                  type="button"
                  className={styles.resetFilter}
                  onClick={onClearCategories}
                >
                  Сбросить ×
                </button>
              )}
            </>
          )}
        </div>

        <div className={styles.controls}>
          <div
            className={styles.typeToggle}
            role="group"
            aria-label="Тип операций"
          >
            <button
              type="button"
              className={`${styles.typeBtn} ${typeFilter === "all" ? styles.typeBtnActive : ""}`}
              onClick={() => setTypeFilter("all")}
            >
              Все
            </button>
            <button
              type="button"
              className={`${styles.typeBtn} ${typeFilter === "expense" ? styles.typeBtnActive : ""}`}
              onClick={() => setTypeFilter("expense")}
            >
              Расходы
            </button>
            <button
              type="button"
              className={`${styles.typeBtn} ${typeFilter === "income" ? styles.typeBtnActive : ""}`}
              onClick={() => setTypeFilter("income")}
            >
              Доходы
            </button>
          </div>
          <OperationsSortSelect value={sortBy} onChange={setSortBy} />
        </div>
      </div>

      {groups.length === 0 ? (
        <div className={styles.empty}>
          По выбранным фильтрам операций за этот месяц нет
        </div>
      ) : (
        groups.map((group) => (
          <section
            key={group.dateKey}
            className={styles.operation_list_section}
          >
            <OperationsGroup
              date={group.title}
              items={group.items}
              total={group.total}
            />
          </section>
        ))
      )}
    </div>
  );
}
