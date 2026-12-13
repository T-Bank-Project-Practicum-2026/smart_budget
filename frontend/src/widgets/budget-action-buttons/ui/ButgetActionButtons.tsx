import React, { useState } from "react";
import Button from "@shared/ui/Button";
import ImportBankStatementModal from "../../../features/importBankStatementModal/ui/ImportBankStatementModal";
import CreateOperationModal from "@/features/operations/ui/CreateOperationModal/CreateOperationModal";
import { BudgetPlanModal } from "@/features/budget-plan/ui/BudgetPlanModal";
import styles from "./ButtonActionButtons.module.scss";

import DownloadIcon from "@shared/ui/logo/download.svg";
import PlusIcon from "@shared/ui/logo/plus.svg";
import SquareChartGantt from "@shared/ui/logo/square-chart-gantt.svg";

type ModalType = "upload" | "add" | "plan" | null;

export default function ButgetActionButtons({ month }: { month: string }) {
  const [openModal, setOpenModal] = useState<ModalType>(null);

  return (
    <div className={styles.container}>
      <Button onClick={() => setOpenModal("upload")} image={DownloadIcon}>
        Загрузить выписку
      </Button>
      <Button onClick={() => setOpenModal("add")} image={PlusIcon}>
        Добавить транзакцию
      </Button>
      <Button onClick={() => setOpenModal("plan")} image={SquareChartGantt}>
        Управление планом
      </Button>

      <ImportBankStatementModal
        isOpen={openModal === "upload"}
        onClose={() => setOpenModal(null)}
      />

      <CreateOperationModal
        isOpen={openModal === "add"}
        onClose={() => setOpenModal(null)}
      />

      {openModal === "plan" && (
        <BudgetPlanModal month={month} onClose={() => setOpenModal(null)} />
      )}
    </div>
  );
}
