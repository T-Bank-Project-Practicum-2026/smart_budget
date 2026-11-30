import { Modal } from "@/shared/ui/Modal/Modal";
import { ChangeEvent, useState } from "react";
import styles from "./ProgressGoalModal.module.scss";
import Button from "@/shared/ui/Button";
import SaveIcon from "../../../shared/ui/logo/save.svg";
import { useProgressGoal } from "../api/useProgressGoal";
import { uuid } from "@/shared/lib/uuid";

export type ProgressGoalModalProps = {
  isOpen: boolean;
  onClose: () => void;
  goalId: string;
  goalName?: string;
};

// "1 234,56" -> "123456" (копейки)
const parseAmountToKopecks = (formatted: string): string => {
  const normalized = formatted.replace(/\s/g, "").replace(",", ".");
  const rubles = Number(normalized || "0");
  if (!Number.isFinite(rubles)) return "0";
  return String(Math.round(rubles * 100));
};

// только цифры + одна запятая + максимум 2 знака после неё
const sanitizeAmount = (value: string): string => {
  let v = value.replace(/[^\d,]/g, "");
  const commaIdx = v.indexOf(",");
  if (commaIdx !== -1) {
    const intPart = v.slice(0, commaIdx);
    const fracPart = v
      .slice(commaIdx + 1)
      .replace(/,/g, "")
      .slice(0, 2);
    v = `${intPart},${fracPart}`;
  }
  return v;
};

export function ProgressGoalModal({
  isOpen,
  onClose,
  goalId,
  goalName,
}: ProgressGoalModalProps) {
  const [amount, setAmount] = useState<string>("");
  const { mutate, isPending, error } = useProgressGoal();

  const handleChangeAmount = (e: ChangeEvent<HTMLInputElement>) => {
    setAmount(sanitizeAmount(e.target.value));
  };

  const handleSubmit = (e: React.FormEvent) => {
    e.preventDefault();
    const kopecks = parseAmountToKopecks(amount);
    if (kopecks === "0") return;

    mutate(
      {
        id: goalId,
        amountKopecks: kopecks,
        idempotencyKey: uuid(),
      },
      {
        onSuccess: () => {
          setAmount("");
          onClose();
        },
      },
    );
  };

  return (
    <Modal isOpen={isOpen} onClose={onClose} title="Пополнить цель">
      <form className={styles.content} onSubmit={handleSubmit}>
        <div className={styles.row}>
          <span>Название</span>
          <p className={styles.goalName}>{goalName ?? "—"}</p>
        </div>

        <div className={styles.row}>
          <span>Сумма пополнения</span>
          <div>
            <input
              placeholder="0,00"
              type="text"
              inputMode="decimal"
              onChange={handleChangeAmount}
              value={amount}
              autoFocus
            />
            <span>₽</span>
          </div>
        </div>

        {error && <p className={styles.error}>Не удалось пополнить цель</p>}

        <div className={styles.actions}>
          <Button type="submit" image={SaveIcon} isDisabled={isPending}>
            {isPending ? "Пополняем..." : "Пополнить"}
          </Button>
        </div>
      </form>
    </Modal>
  );
}
