import { useState } from "react";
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
  const [isOpen, setIsOpen] = useState(true);

  return (
    <div className={styles.container}>
      <div
        role="button"
        aria-expanded={isOpen}
        className={styles.toggle}
        onClick={() => setIsOpen((v) => !v)}
      >
        <ExpensesHeader
          date={date}
          total={total}
          items={items}
          isOpen={isOpen}
        />
      </div>
      <div className={styles.collapse} data-open={isOpen}>
        <div className={styles.content}>
          {items.map((item) => (
            <ExpensesBody key={item.id} {...item} />
          ))}
        </div>
      </div>
    </div>
  );
}

export default OperationsGroup;
