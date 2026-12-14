import { useState } from "react";
import Button from "../../../shared/ui/Button";
import ImportBankStatementModal from "../../../features/importBankStatementModal/ui/ImportBankStatementModal";
import styles from "./ProfileActionButtons.module.scss";

import DownloadIcon from "../../../shared/ui/logo/download.svg";
import PlusIcon from "../../../shared/ui/logo/plus.svg";
import LogoutIcon from "../../../shared/ui/logo/log-out.svg";
import { useLogout } from "../../../features/auth/api/useLogout";
import { useNavigate } from "react-router-dom";

type ModalType = "upload" | null;

export default function ProfileActionButtons() {
  const [openModal, setOpenModal] = useState<ModalType>(null);
  const navigate = useNavigate();

  const { mutate, isPending, error } = useLogout();

  const logoutOnClick = () => {
    mutate(undefined, {
      onSuccess: () => navigate("/", { replace: true }),
    });
  };

  return (
    <div className={styles.container}>
      <Button onClick={() => setOpenModal("upload")} image={DownloadIcon}>
        Загрузить выписку
      </Button>
      <Button
        style={styles.logout}
        image={LogoutIcon}
        onClick={logoutOnClick}
        isDisabled={isPending}
      >
        Выйти
      </Button>

      {error && <span role="alert">Не удалось выйти: {error.message}</span>}

      <ImportBankStatementModal
        isOpen={openModal === "upload"}
        onClose={() => setOpenModal(null)}
      />
    </div>
  );
}
