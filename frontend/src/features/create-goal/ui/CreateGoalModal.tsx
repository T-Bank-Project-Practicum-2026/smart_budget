import { Modal } from "@/shared/ui/Modal/Modal";
import { ChangeEvent, useState } from "react";
import { useNavigate } from "react-router-dom";
import styles from "./CreateGoalModal.module.scss";
import Button from "@/shared/ui/Button";
import SaveIcon from "../../../shared/ui/logo/save.svg";
import { useTbankImport } from "@/features/imports/api/useTbankImport";

export type CreateGoalModalProps = {
  isOpen: boolean;
  onClose: () => void;
};

export function CreateGoalModal({ isOpen, onClose }: CreateGoalModalProps) {
  const [title, setTitle] = useState<string>("");
  const [total, setTotal] = useState(10000);
  const [accumulated, setAccumulated] = useState<string>("0");
  const [deadline, setDeadline] = useState<string>(
    new Date().toLocaleDateString(),
  );

  //   const { mutate, isPending, error } = useTbankImport();
  const navigate = useNavigate();

  const handleSubmit = (e: React.FormEvent) => {
    e.preventDefault();
  };

  const handleChangeAccumulated = (e: ChangeEvent<HTMLInputElement>) => {
    const raw = e.target.value.replace(/\D/g, "").replace(/^0+/, "");

    const formatted = raw.replace(/\B(?=(\d{3})+(?!\d))/g, " ");
    setAccumulated(formatted);
  };

  return (
    <Modal isOpen={isOpen} onClose={onClose} title="Создать цель">
      <form className={styles.content} onSubmit={handleSubmit}>
        <div className={styles.row}>
          <span>Название</span>
          <input
            placeholder="Название"
            type="text"
            onChange={(e) => {
              setTitle(e.target.value);
            }}
            value={title}
          />
        </div>

        <div className={styles.row}>
          <span>Необходимо накопить</span>
          <div>
            <input
              placeholder="Сумма"
              type="text"
              onChange={(e) => {
                handleChangeAccumulated(e);
              }}
              value={accumulated}
            />
            <span>₽</span>
          </div>
        </div>

        <div className={styles.row}>
          <span>Уже накоплено</span>
          <div>
            <input
              placeholder="0"
              type="text"
              onChange={(e) => {
                handleChangeAccumulated(e);
              }}
              value={accumulated}
            />
            <span>₽</span>
          </div>
        </div>

        <div className={styles.row}>
          <span>Срок</span>

          <input
            placeholder="Срок"
            type="date"
            onChange={(e) => {
              setDeadline(e.target.value);
            }}
            value={deadline}
          />
        </div>

        <div className={styles.actions}>
          <Button type="submit" image={SaveIcon}>
            Создать
          </Button>
        </div>
      </form>
    </Modal>
  );
}
