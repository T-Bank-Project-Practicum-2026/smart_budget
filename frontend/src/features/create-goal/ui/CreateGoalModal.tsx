import { Modal } from "@/shared/ui/Modal/Modal";
import { ChangeEvent, useState } from "react";
import { useNavigate } from "react-router-dom";
import styles from "./CreateGoalModal.module.scss";
import Button from "@/shared/ui/Button";
import SaveIcon from "../../../shared/ui/logo/save.svg";
import { useCreateGoal } from "../api/useCreateGoal";

export type CreateGoalModalProps = {
  isOpen: boolean;
  onClose: () => void;
};

// "1 234 567" -> "1234567"
const parseAmountToKopecks = (formatted: string): string => {
  const rubles = Number(formatted.replace(/\D/g, "") || "0");
  return String(rubles * 100);
};

export function CreateGoalModal({ isOpen, onClose }: CreateGoalModalProps) {
  const [title, setTitle] = useState<string>("");
  const [target, setTarget] = useState<string>(""); // сумма цели
  const [accumulated, setAccumulated] = useState<string>("0"); // уже накоплено
  const [deadline, setDeadline] = useState<string>(
    new Date().toISOString().slice(0, 10),
  );

  const navigate = useNavigate();
  const { mutate, isPending, error } = useCreateGoal();

  const handleChangeAmount =
    (setter: (v: string) => void) => (e: ChangeEvent<HTMLInputElement>) => {
      const raw = e.target.value.replace(/\D/g, "").replace(/^0+/, "");
      const formatted = raw.replace(/\B(?=(\d{3})+(?!\d))/g, " ");
      setter(formatted);
    };

  const handleSubmit = (e: React.FormEvent) => {
    e.preventDefault();
    if (!title.trim()) return;

    mutate(
      {
        name: title.trim(),
        deadline: new Date(deadline).toISOString(),
        targetKopecks: parseAmountToKopecks(target),
      },
      {
        onSuccess: () => {
          setTitle("");
          setTarget("");
          setAccumulated("0");
          onClose();
          navigate("/goals");
        },
      },
    );
  };

  return (
    <Modal isOpen={isOpen} onClose={onClose} title="Создать цель">
      <form className={styles.content} onSubmit={handleSubmit}>
        <div className={styles.row}>
          <span>Название</span>
          <input
            placeholder="Название"
            type="text"
            onChange={(e) => setTitle(e.target.value)}
            value={title}
          />
        </div>

        <div className={styles.row}>
          <span>Необходимо накопить</span>
          <div>
            <input
              placeholder="Сумма"
              type="text"
              inputMode="numeric"
              onChange={handleChangeAmount(setTarget)}
              value={target}
            />
            <span>₽</span>
          </div>
        </div>

        <div className={styles.row}>
          <span>Срок</span>
          <input
            placeholder="Срок"
            type="date"
            onChange={(e) => setDeadline(e.target.value)}
            value={deadline}
          />
        </div>

        {error && <p className={styles.error}>Не удалось создать цель</p>}

        <div className={styles.actions}>
          <Button type="submit" image={SaveIcon} isDisabled={isPending}>
            {isPending ? "Создаём..." : "Создать"}
          </Button>
        </div>
      </form>
    </Modal>
  );
}
