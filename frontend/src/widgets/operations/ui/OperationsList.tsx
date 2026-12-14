import Operation from "@/entities/operation/ui/OperationsGroup";
import { OperationsSkeleton } from "@/entities/operation/ui/OperationsSkeleton";
import styles from "./OperationsList.module.scss";
import { useOperations } from "@/entities/operation/api/useOperations";
import {
  groupOperationsByDay,
  formatTime,
} from "@/shared/lib/group-operations";
import OperationsGroup from "@/entities/operation/ui/OperationsGroup";

export function OperationsList({ month }: { month: string }) {
  const operations = useOperations();

  if (operations.isPending) {
    return <OperationsSkeleton />;
  }

  if (operations.isError) {
    return <div>Не удалось загрузить операции</div>;
  }

  const monthOperations = (operations.data ?? []).filter(
    (o) => o.month === month,
  );

  if (monthOperations.length === 0) {
    return <div>Операций за этот месяц нет</div>;
  }

  const groups = groupOperationsByDay(monthOperations);

  return (
    <div className={styles.list}>
      {groups.map((group) => (
        <section key={group.dateKey} className={styles.operation_list_section}>
          <OperationsGroup
            date={group.title}
            items={group.items}
            total={group.total}
          />
        </section>
      ))}
    </div>
  );
}
