import ExpensesWrapper from "@/shared/ui/ExpensesWrapper/ExpensesWrapper";
import styles from "./OperationsGroup.module.scss";
import { Operation } from "@/shared/api/endpoints/getOperations";
import ExpensesHeader from "@/shared/ui/ExpensesHeader";
import { ExpensesBody } from "@/shared/ui/ExpensesBody";

export type OperationsGroupProps = {
  date: string;
  items: Operation[];
  total: number;
};

function OperationsGroup({ date, items, total }: OperationsGroupProps) {
  return (
    <div className={styles.container}>
      <ExpensesHeader date={date} total={total} />
      <div className={styles.content}>
        {items.map((item) => (
          <ExpensesBody {...item} />
        ))}
      </div>
    </div>
  );
}

export default OperationsGroup;
