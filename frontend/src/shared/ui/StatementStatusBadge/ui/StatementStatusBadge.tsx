import { StatementStatusInfo } from "@/shared/config/importStatementStatuses";
import styles from "./StatementStatusBadge.module.scss";

function StatementStatusBadge(data: StatementStatusInfo) {
  return (
    <div
      style={{
        backgroundColor: `${data.color}75`,
        border: `2px solid ${data.color}`,
      }}
      className={styles.container}
    >
      <img src={data.icon} />
      <span>{data.title}</span>
    </div>
  );
}

export default StatementStatusBadge;
