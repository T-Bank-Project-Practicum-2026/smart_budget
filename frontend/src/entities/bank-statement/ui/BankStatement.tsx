import { Import } from "../../../shared/api/endpoints/imports";
import styles from "./BankStatement.module.scss";
import FileIcon from "../../../shared/ui/logo/file.svg";
import { formatDate } from "../../../shared/lib/format-date";
import {
  getStatementStatusInfo,
  statementStatuses,
} from "@/shared/config/importStatementStatuses";
import StatementStatusBadge from "@/shared/ui/StatementStatusBadge/ui/StatementStatusBadge";

import InfoIcon from "@shared/ui/logo/info.svg";
import CircleXIcon from "@shared/ui/logo/circle-x.svg";
import RepeatIcon from "@shared/ui/logo/repeat.svg";
import SwordsIcon from "@shared/ui/logo/swords.svg";
import CircleCheckIcon from "@shared/ui/logo/circle-check.svg";
import CircleChevronsRightIcon from "@shared/ui/logo/circle-chevrons-right.svg";

type BankStatementProps = {
  data: Import;
};

function BankStatement({ data }: BankStatementProps) {
  const statusInfo = getStatementStatusInfo(data.status);

  return (
    <div className={styles.container}>
      <div className={styles.title}>
        <div className={styles.logo}>
          <img src={FileIcon} alt="" />
        </div>
        <span>Информация о загруженной выписке: {data.fileName}</span>
      </div>

      <div className={styles.row}>
        <div className={styles.row_title}>
          <img src={InfoIcon} alt="" />
          <span>Статус</span>
        </div>
        <StatementStatusBadge {...statusInfo} />
      </div>

      <div className={styles.row}>
        <div className={styles.row_title}>
          <img src={CircleCheckIcon} alt="" />
          <span>Успешно добавленных транзакций</span>
        </div>
        <span>{data.importedRows}</span>
      </div>

      <div className={styles.row}>
        <div className={styles.row_title}>
          <img src={CircleChevronsRightIcon} alt="" />
          <span>Пропущенных транзаций</span>
        </div>
        <span>{data.skippedRows}</span>
      </div>

      <div className={styles.row}>
        <div className={styles.row_title}>
          <img src={RepeatIcon} alt="" />
          <span>Повторных транзакций</span>
        </div>
        <span>{data.duplicateRows}</span>
      </div>

      <div className={styles.row}>
        <div className={styles.row_title}>
          <img src={SwordsIcon} alt="" />
          <span>Конфликтующих транзакций</span>
        </div>
        <span>{data.conflictRows}</span>
      </div>

      <div className={styles.row}>
        <div className={styles.row_title}>
          <img src={CircleXIcon} alt="" />
          <span>Неуспешно добавленных транзакций</span>
        </div>
        <span>{data.failedRows}</span>
      </div>

      <div className={styles.date}>
        <span>{formatDate(data.createdAt)}</span>
      </div>
    </div>
  );
}

export default BankStatement;
