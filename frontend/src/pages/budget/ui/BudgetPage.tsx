import { RadialChart } from "../../../widgets/radial-chart/ui/RadialChart";
import Container from "../../../shared/ui/Container";
import { CategoryBadgeWrapper } from "../../../widgets/CategoryBadgeWrapper";
import ExpensesWrapper from "../../../shared/ui/ExpensesWrapper/ExpensesWrapper";
import styles from "./ButgetPage.module.scss";
import { RadialChartSkeleton } from "../../../widgets/radial-chart/ui/RadialChartSkeleton";
import ButgetActionButtons from "../../../widgets/budget-action-buttons/ui/ButgetActionButtons";
import { useExpenses } from "@/widgets/radial-chart/api/useExpenses";
import { useState } from "react";
import { useOperations } from "@/entities/operation/api/useOperations";
import { OperationsList } from "@/widgets/operations/ui/OperationsList";

export function BudgetPage() {
  const [month, setMonth] = useState<string>("2026-10");
  const operations = useOperations();

  return (
    <div className={styles.page}>
      <section className={styles.section}>
        <h1>Бюджет на октябрь</h1>
        <RadialChart month={month} size={240} thickness={32} />
      </section>

      <section>
        <ButgetActionButtons />
      </section>

      <section className={styles.section}>
        <h2>Расходы по категориям в октябре</h2>
        {/* <CategoryBadgeWrapper /> */}
      </section>

      {/* {operations.data && (
        <section className={styles.section}>
          {operations.data.map((operation) => (
            <div>{JSON.stringify(operation)}</div>
          ))}
        </section>
      )} */}

      <section className={styles.section}>
        <OperationsList />
      </section>
    </div>
  );
}
