import Operation from "@/entities/operation/ui/OperationsGroup";
import styles from "./OperationsList.module.scss";
import { useOperations } from "@/entities/operation/api/useOperations";
import {
  groupOperationsByDay,
  formatTime,
} from "@/shared/lib/group-operations";
import OperationsGroup from "@/entities/operation/ui/OperationsGroup";

export function OperationsList() {
  const operations = useOperations();

  if (operations.isPending) {
    return <div>Загрузка операций...</div>;
  }

  if (operations.isError) {
    return <div>Не удалось загрузить операции</div>;
  }

  if (!operations.data || operations.data.length === 0) {
    return <div>Операций пока нет</div>;
  }

  const groups = groupOperationsByDay(operations.data);

  console.log(groups);

  return (
    <div className={styles.list}>
      {groups.map((group) => (
        <section key={group.dateKey} className={styles.section}>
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
