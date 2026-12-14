import { RadialChart } from "../../../widgets/radial-chart/ui/RadialChart";
import Container from "../../../shared/ui/Container";
import { CategoryBadgeWrapper } from "../../../widgets/CategoryBadgeWrapper";
import ExpensesWrapper from "../../../shared/ui/ExpensesWrapper/ExpensesWrapper";
import styles from "./ButgetPage.module.scss";
import { RadialChartSkeleton } from "../../../widgets/radial-chart/ui/RadialChartSkeleton";
import ButgetActionButtons from "../../../widgets/budget-action-buttons/ui/ButgetActionButtons";
import { useExpenses } from "@/widgets/radial-chart/api/useExpenses";
import { useEffect, useState } from "react";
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

  return (
    <div className={styles.page}>
      <section className={styles.section}>
        <h1 className={styles.title}>
          Бюджет на {MONTH_NAMES[month.month - 1].default}
          <MonthPicker
            value={month.date}
            onChange={(v) => {
              const [y, m] = v.split("-").map(Number);
              setMonth(getYearMonth(new Date(y, m - 1, 1)));
            }}
          />
        </h1>
        <RadialChart month={month.date} size={240} thickness={32} />
      </section>

      <section className={styles.section}>
        <ButgetActionButtons month={month.date} />
      </section>

      <section className={styles.section}>
        <h2>
          Расходы по категориям в {MONTH_NAMES[month.month - 1].declension}
        </h2>
        <CategoryBadgeWrapper month={month.date} />
      </section>

      <section className={styles.section}>
        <OperationsList month={month.date} />
      </section>
    </div>
  );
}
