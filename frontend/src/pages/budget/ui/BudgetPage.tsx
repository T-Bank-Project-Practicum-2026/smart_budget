import { RadialChart } from "../../../widgets/radial-chart/ui/RadialChart";
import {
  CategoryBadgeWrapper,
  CategoryFlowType,
} from "../../../widgets/CategoryBadgeWrapper/ui/CategoryBadgeWrapper";
import styles from "./ButgetPage.module.scss";
import ButgetActionButtons from "../../../widgets/budget-action-buttons/ui/ButgetActionButtons";
import { useState } from "react";
import { MonthPicker } from "@/shared/ui/MonthPicker/MonthPicker";
import { OperationsList } from "@/widgets/operations/ui/OperationsList";

type DateObject = {
  date: string;
  month: number;
  year: number;
};

function getYearMonth(date: Date = new Date()): DateObject {
  const y = date.getFullYear();
  const m = Number(String(date.getMonth() + 1).padStart(2, "0"));
  return { date: `${y}-${String(m).padStart(2, "0")}`, year: y, month: m };
}

export const MONTH_NAMES = [
  { default: "январь", declension: "январе" },
  { default: "февраль", declension: "феврале" },
  { default: "март", declension: "марте" },
  { default: "апрель", declension: "апреле" },
  { default: "май", declension: "мае" },
  { default: "июнь", declension: "июне" },
  { default: "июль", declension: "июле" },
  { default: "август", declension: "августе" },
  { default: "сентябрь", declension: "сентябре" },
  { default: "октябрь", declension: "октябре" },
  { default: "ноябрь", declension: "ноябре" },
  { default: "декабрь", declension: "декабре" },
] as const;

export function BudgetPage() {
  const [month, setMonth] = useState<DateObject>(() => getYearMonth());
  const [flowType, setFlowType] = useState<CategoryFlowType>("expense");
  const [selectedCategories, setSelectedCategories] = useState<string[]>([]);

  const handleMonthChange = (v: string) => {
    const [y, m] = v.split("-").map(Number);
    setMonth(getYearMonth(new Date(y, m - 1, 1)));
    setSelectedCategories([]);
  };

  const handleFlowTypeChange = (next: CategoryFlowType) => {
    setFlowType(next);
    setSelectedCategories([]);
  };

  const handleToggleCategory = (categoryId: string) => {
    setSelectedCategories((prev) =>
      prev.includes(categoryId)
        ? prev.filter((id) => id !== categoryId)
        : [...prev, categoryId],
    );
  };

  return (
    <div className={styles.page}>
      <section className={styles.section}>
        <h1 className={styles.title}>
          Бюджет на {MONTH_NAMES[month.month - 1].default}
          <MonthPicker value={month.date} onChange={handleMonthChange} />
        </h1>
        <RadialChart month={month.date} size={240} thickness={32} />
      </section>

      <section className={styles.section}>
        <ButgetActionButtons month={month.date} />
      </section>

      <section className={styles.section}>
        <div className={styles.categoriesHeader}>
          <h2 className={styles.categoriesTitle}>
            {flowType === "expense"
              ? "Расходы по категориям"
              : "Доходы по категориям"}{" "}
            в {MONTH_NAMES[month.month - 1].declension}
          </h2>
          <div className={styles.flowToggle}>
            <button
              type="button"
              className={`${styles.flowBtn} ${flowType === "expense" ? styles.flowBtnActive : ""}`}
              onClick={() => handleFlowTypeChange("expense")}
            >
              Расходы
            </button>
            <button
              type="button"
              className={`${styles.flowBtn} ${flowType === "income" ? styles.flowBtnActive : ""}`}
              onClick={() => handleFlowTypeChange("income")}
            >
              Доходы
            </button>
          </div>
        </div>
        <CategoryBadgeWrapper
          month={month.date}
          flowType={flowType}
          selectedCategories={selectedCategories}
          onToggleCategory={handleToggleCategory}
        />
      </section>

      <section className={styles.section}>
        <OperationsList
          month={month.date}
          selectedCategories={selectedCategories}
          onClearCategories={() => setSelectedCategories([])}
        />
      </section>
    </div>
  );
}
